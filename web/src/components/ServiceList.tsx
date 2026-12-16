import { lazy, Suspense, useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react';
import { startFollowing, startVisibleReads } from '../lib/visibleReads';
// Fetched when the in-place mail setup opens, as on the DNS page (alpha.118:
// the route's budget had 0.33 KiB left). / Posta kurulumu açılınca getirilir.
const MailSetupDialog = lazy(() => import('./MailSetupDialog').then((module) => ({ default: module.MailSetupDialog })));
// Slice S3: the database tool's own lines on its entry, a chunk of their own.
const DBManagerEntryLines = lazy(() => import('./dbmanager/DBManagerEntryLines').then((module) => ({ default: module.DBManagerEntryLines })));
import { Settings, Play, Power, StopCircle, RotateCw, RefreshCw, ScanSearch, DownloadCloud, ChevronDown, ChevronRight, Trash2, ShieldOff, Layers, Globe, Database, Mail, Network, Shield, Zap, FolderUp, Activity, Boxes, Clock, Wrench } from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { formatDateTime } from '../lib/dateFormat';
import { Button, Checking, CouldNotCheck, Dialog, EmptyState, ErrorBanner, KeepWords, SearchInput, Spinner, StatusDot } from './ui';
import { PageHeader } from './PageHeader';
import { readApiError, apiErrorText, type ApiError } from '../lib/apiError';
import { ServiceActionNotice, isServiceActionOutcome } from './ServiceActionNotice';
import { readServiceActionNote } from '../lib/serviceActionNote';
import { invalidate, lastKnown, readQuietly, useInvalidation, useRemote } from '../lib/remote';
import {
    canonicalMailHostname,
    decodeMailHostnameIdentity,
    decodeManagedMailProfiles,
    useComponentOperation,
    type MailHostnameIdentity,
    type ManagedMailProfile,
} from './ComponentOperation';
import { Link, useLocation, useNavigate } from '../router';
import { FirewallBar } from './FirewallPanel';
import { componentStateWord, isServiceRunning, phpBindingOf, phpNotReadyHintKey } from '../lib/serviceStatus';
import { decodeCandidateVersion, decodeRepoInfo, type RepoInfo } from '../lib/componentRepo';
import { decodeInstallPreview, installPreviewURL, shortCandidate, versionOfPackage, type InstallStep } from '../lib/installPreview';
import { decodeInstallPlan, defaultPHPVersion, installedPHPVersions, installPlanURL, PHP_VERSION_TOOLS, togetherQualifier } from '../lib/installPlan';
import { InstallRequirements } from './InstallRequirements';
import { decodeRoundcubeUpdate, ROUNDCUBE_UPDATE_URL } from '../lib/roundcubeUpdate';
import { OpenWebmailLink, RoundcubeUpdateDialog, RoundcubeUpdateProgress, useRoundcubeUpdate } from './RoundcubeUpdateFlow';
import { supportFor, useSupportTable, type SupportComponent } from '../lib/supportTable';
import { SupportBadge, supportConfirmation } from './SupportMark';
import { NodePatches } from './NodePatches';
import { NodeSandboxCard } from './NodeSandboxCard';
import { SECURITY_EMERGENCIES_URL, decodeEmergencyList, emergencyPath, rowsWithOpenEmergency } from '../lib/securityEmergency';
import { InstallPreviewNotes, installPreviewAckKey, installPreviewGate } from './InstallPreviewNotes';
import { VendorLaneDialog } from './VendorLaneDialog';
import { LANE_FOR_COMPONENT } from '../lib/vendorLane';
import { testedMark } from '../lib/testedVersions';
import { lifeDate } from './LifeLine';
import type { TranslationKey } from '../i18n/en';
import { useServerSetup } from './ServerSetupGate';
import { publishComponentCensus } from '../lib/componentCensus';
import { componentDescription, componentName } from '../lib/componentName';
import { mailProfileName, webmailReportsProblem } from '../lib/mailProfileText';
import { decodeReadyBundles, bundleChipState, bundleName, type ReadyBundle } from '../lib/readyBundles';
import { componentIcon } from '../lib/componentIcons';
import { packageVersionFacts } from '../lib/packageVersion';
import { BundleInstallDialog, ReadyBundleStrip, useBundleSequence, type BundleChoices } from './ReadyBundleStrip';
import { WebmailRepairButton } from './WebmailRepairButton';
import { decodeRemovalTraces, RemovalTracesNote, type RemovalTraces } from './RemovalTraces';
import { decodeRemovalPlan, InstallNeedsDialog, removalPlanRefused, RemovalPlanGroups, type RemovalPlan } from './RemovalPlan';
import { followRemovalOperation, newRemovalRequestID, removalPhaseText } from '../lib/removalOperation';
import { REQUEST_ID_HEADER } from '../lib/requestIdentity';
import { confirmAction } from '../lib/confirmAction';
import { answerBody, decodePHPToolMoveFailure, phpToolForService, readPHPTools, PHP_TOOL_SERVICE_ID, type PHPToolMoveFailure, type PHPToolsInfo, phpToolCauseText } from '../lib/phpTools';
import { storageArea } from '../lib/browserStorage';

// One installed copy of a runtime (B3b): php8.3-fpm is an instance, a Node
// tree under /opt/celikpanel/runtimes is an instance. `unit` empty means the
// copy has no daemon of its own — no status, no start/stop for it.
// Bir runtime'ın kurulu tek kopyası (B3b): php8.3-fpm bir kopyadır,
// /opt/celikpanel/runtimes altındaki bir Node ağacı bir kopyadır. `unit` boşsa
// kopyanın kendine ait daemon'ı yoktur — durumu da başlat/durduru da olmaz.
interface ServiceInstance {
    version: string;
    unit?: string;
    path?: string;
    managed: boolean;
    status?: string;
    size_bytes?: number;
}

interface ManagedService {
    id: string;
    /** The real systemd unit the scan found (BIND's id is "bind", unit "named"). */
    /** Taramanın bulduğu gerçek systemd unit'i (BIND id'si "bind", unit'i "named"). */
    unit?: string;
    name: string;
    description: string;
    icon: string;
    category: string;
    versions: string[];
    instances?: ServiceInstance[];
    /** "unknown" until this host has actually been observed. */
    /** Bu makine gerçekten gözlenene dek "unknown". */
    status: string;
    /**
     * Three answers, not two: true = observed present, false = observed
     * absent, null = this panel has never looked at this server for this
     * component. Null is NOT "no" — the screen must say "not checked yet" and
     * offer the check instead of reporting an inventory nobody took.
     *
     * Üç yanıt, iki değil: true = gözlendi ve var, false = gözlendi ve yok,
     * null = bu panel bu sunucuya bu bileşen için hiç bakmadı. Null "hayır"
     * DEĞİLDİR — ekran, kimsenin yapmadığı bir envanteri bildirmek yerine
     * "henüz bakılmadı" demeli ve bakmayı önermelidir.
     */
    is_installed: boolean | null;
    /** Which question the server answered: systemd unit, package, or app files. */
    /** Sunucunun hangi soruyu yanıtladığı: systemd unit'i, paket ya da uygulama dosyaları. */
    installed_evidence?: 'systemd_unit' | 'package' | 'application_files' | 'carried';
    /** Slice S3: the database tool's own block (its lines are DBManagerEntryLines'). */
    dbmanager?: { removal_note?: { en?: unknown; tr?: unknown } | null; can_turn_on?: unknown; can_turn_off?: unknown };
    conflict_with?: string;
    not_offered?: boolean;
    not_offered_kind?: 'integration' | 'distribution';
    not_offered_reason?: string;
    requires_missing?: string[];
    /** alpha.123 (D-045): the role this component fills ("web-server"). */
    provides?: string[];
    /** alpha.118: an installed tool's requirements that are gone (phpPgAdmin without PostgreSQL). */
    needs_missing?: string[];
    kind?: 'service' | 'runtime' | 'tool';
    packages?: string[];
    ports?: string[];
    /** Exact installed version package to reuse for a safe idempotent repair. */
    /** Güvenli ve idempotent onarımda yeniden kullanılacak tam kurulu sürüm paketi. */
    repair_package?: string;
    /** False when a versioned apt install cannot be tied to one exact package. */
    /** Sürümlü apt kurulumu tek bir kesin paketle eşleştirilemiyorsa false olur. */
    repair_available: boolean;
    /** alpha.104: the PHP version an installed PHP tool is served from. */
    /** Kurulu bir PHP aracının sunulduğu PHP sürümü. */
    php_binding?: { version: string; socket_ready: boolean; version_installed: boolean };
    /** alpha.118: installed and starting by itself after its first signature download (ClamAV). */
    /** İlk imza indirmesinden sonra kendiliğinden başlayacak (ClamAV). */
    waiting?: 'first_signatures';
}

interface ManagedServicesSnapshot {
    services: ManagedService[];
    profiles: ManagedMailProfile[];
    // The ready bundles (alpha.94); an empty list from an older Panel or an
    // answer that is not the contract, so no strip offers an action then.
    // Hazır paketler; eski Panel'de ya da sözleşme dışı yanıtta boş liste.
    bundles: ReadyBundle[];
    scannedAt: string | null;
    // The scan's age on the server's clock at the answer; null from an older
    // server or with no scan. / Taramanın yanıt anında sunucu saatiyle yaşı;
    // eski sunucuda ya da tarama yoksa null.
    scanAgeSeconds: number | null;
    dnsIdentityReady: boolean;
    mailHostname: MailHostnameIdentity;
    mailDNSGuidance: MailDNSGuidance | null;
    // The Panel's record of a Roundcube install or removal that did not
    // finish (alpha.95, additive); null when there is none or from an older
    // Panel. Only then does the row offer the leftovers cleanup.
    // Bitmeyen Roundcube kurulumu ya da kaldırması kaydı; yoksa null.
    webmailCleanup: WebmailCleanupRecord | null;
}
type WebmailCleanupRecord = 'install_failed' | 'removal_incomplete';
const decodeWebmailCleanup = (value: unknown): WebmailCleanupRecord | null => (value === 'install_failed' || value === 'removal_incomplete' ? value : null);
// Slice S4: the PHP database tools are not installed new; the database tool replaces them.
const replacedByDatabaseTool = (id: string) => id === 'phpmyadmin' || id === 'phppgadmin';
// A server that does not have a PHP database tool gets no row for it: the row
// would only say it was replaced. Where one is installed its row stays, with
// its removal offer.
// PHP veritabanı aracı kurulu olmayan sunucuda o aracın satırı çizilmez;
// kurulu olduğu yerde satır, kaldırma önerisiyle kalır.
const listedOnThisServer = (service: ManagedService) => !replacedByDatabaseTool(service.id) || service.is_installed === true;
// Where the mail record is created when this server is the secondary DNS
// server (cmd/panel mailProfileDNSGuidance, additive 2026-10-16). Every value
// is re-checked; anything unexpected drops only the guidance, never the page.
// Ikincil DNS sunucusunda posta kaydinin olusturulacagi yer.
interface MailDNSGuidance { primaryNameserver: string; primaryIP: string; recordName: string; recordValue: string; peerRecordChannel: boolean }
const guidanceName = (value: unknown) => typeof value === 'string' && value.length <= 253 && /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z0-9-]+$/i.test(value) ? value : '';
const guidanceIPv4 = (value: unknown) => typeof value === 'string' && /^(\d{1,3}\.){3}\d{1,3}$/.test(value) ? value : '';
function decodeMailDNSGuidance(value: unknown): MailDNSGuidance | null {
    if (!value || typeof value !== 'object') return null;
    const payload = value as Record<string, unknown>;
    if (payload.reason !== 'dns_secondary' || payload.record_type !== 'A') return null;
    return {
        primaryNameserver: guidanceName(payload.primary_nameserver),
        primaryIP: guidanceIPv4(payload.primary_ip),
        recordName: guidanceName(payload.record_name),
        recordValue: guidanceIPv4(payload.record_value),
        // Additive (2026-10-16): an older server does not say, which reads as
        // no channel - the record is then added by hand, as before.
        peerRecordChannel: payload.peer_record_channel === true,
    };
}
type ServiceLifecycleAction = 'start' | 'stop' | 'restart';

interface HostMutationReadiness {
    ready: boolean;
    code?: 'HOST_MUTATION_BUSY' | 'HOST_MUTATION_UNAVAILABLE';
    reason?: 'panel_operation_active' | 'agent_mutation_active' | 'host_lock_busy' | 'package_manager_active' | 'state_unverified';
}

type PendingComponentAction =
    | { kind: 'service'; service: ManagedService; action: ServiceLifecycleAction }
    | { kind: 'instance'; service: ManagedService; unit: string; action: ServiceLifecycleAction }
    | { kind: 'repair'; service: ManagedService }
    | { kind: 'install-package'; service: ManagedService; pkg: string; version: string }
    | { kind: 'install-node'; service: ManagedService; version: string };

/**
 * Why the components' state is unverified (D-024: a screen does not claim
 * what did not happen).
 * - action: a component action was sent and the state after it could not be
 *   confirmed, so the action may have completed.
 * - read: no action was sent from this page; reading the state failed (the
 *   automatic check, a load or Rescan). `error` is that read's answer, kept
 *   in memory only; null when no answer came back or it could not be parsed.
 * An action's unknown outcome is never replaced by a later failed read.
 * Bileşen durumunun neden doğrulanmadığı. action: bir işlem gönderildi ve
 * sonrası doğrulanamadı. read: bu sayfa işlem göndermedi, durum okunamadı.
 * Bir işlemin bilinmeyen sonucu sonraki başarısız okumayla silinmez.
 */
type UnverifiedCause = { kind: 'action' } | { kind: 'read'; error: ApiError | null };

interface ServiceVerificationState {
    unverified: boolean;
    baselineScannedAt: string | null;
    cause: UnverifiedCause;
}

const unverifiedByAction: UnverifiedCause = { kind: 'action' };

const serviceVerificationStorageKey = 'celikpanel.components.unverified-state';

function isServiceInstance(value: unknown): value is ServiceInstance {
    if (!value || typeof value !== 'object') return false;
    const instance = value as Record<string, unknown>;
    return (
        typeof instance.version === 'string' &&
        typeof instance.managed === 'boolean' &&
        (instance.unit === undefined || typeof instance.unit === 'string') &&
        (instance.path === undefined || typeof instance.path === 'string') &&
        (instance.status === undefined || typeof instance.status === 'string') &&
        (instance.size_bytes === undefined || typeof instance.size_bytes === 'number')
    );
}

function isManagedService(value: unknown): value is ManagedService {
    if (!value || typeof value !== 'object') return false;
    const service = value as Record<string, unknown>;
    return (
        typeof service.id === 'string' &&
        typeof service.name === 'string' &&
        typeof service.description === 'string' &&
        typeof service.icon === 'string' &&
        typeof service.category === 'string' &&
        typeof service.status === 'string' &&
        // Null is a first-class answer here ("never observed"), so it is
        // accepted; anything else still fails the payload closed.
        // Null burada birinci sınıf bir yanıttır ("hiç gözlenmedi").
        (service.is_installed === null || typeof service.is_installed === 'boolean') &&
        Array.isArray(service.versions) &&
        service.versions.every((version) => typeof version === 'string') &&
        (service.instances === undefined ||
            (Array.isArray(service.instances) && service.instances.every(isServiceInstance))) &&
        (service.ports === undefined ||
            (Array.isArray(service.ports) && service.ports.every((port) => typeof port === 'string'))) &&
        (service.repair_available === undefined || typeof service.repair_available === 'boolean') &&
        (service.waiting === undefined || service.waiting === 'first_signatures')
    );
}

// A snapshot is trusted only after validating the fields this screen uses.
// An array-shaped error or half-written payload must never unlock mutations.
// Bir snapshot yalnız bu ekranın kullandığı alanlar doğrulandıktan sonra
// güvenilir sayılır. Dizi görünümlü hata ya da yarım yük mutasyon kilidini
// asla açmamalıdır.
function parseManagedServicesSnapshot(value: unknown): ManagedServicesSnapshot | null {
    if (!value || typeof value !== 'object') return null;
    const payload = value as Record<string, unknown>;
    if (!Array.isArray(payload.services) || !payload.services.every(isManagedService)) return null;
    const serviceIDs = new Set<string>();
    for (const service of payload.services) {
        if (
            service.id.trim() !== service.id
            || service.id === ''
            || serviceIDs.has(service.id)
        ) {
            return null;
        }
        serviceIDs.add(service.id);
    }
    const profiles = decodeManagedMailProfiles(payload.profiles, serviceIDs);
    if (profiles === null) return null;
    const mailHostname = decodeMailHostnameIdentity(payload.mail_hostname);
    if (mailHostname === null) return null;
    if (
        typeof payload.dns_identity_ready !== 'boolean'
        ||
        payload.scanned_at !== undefined
        && payload.scanned_at !== null
        && (
            typeof payload.scanned_at !== 'string'
            || !Number.isFinite(Date.parse(payload.scanned_at))
        )
        // Optional; when present, a finite number next to a stamp.
        // İsteğe bağlı; varsa bir damganın yanında sonlu bir sayı.
        || payload.scan_age_seconds !== undefined
        && payload.scan_age_seconds !== null
        && (
            typeof payload.scan_age_seconds !== 'number'
            || !Number.isFinite(payload.scan_age_seconds)
            || typeof payload.scanned_at !== 'string'
        )
    ) {
        return null;
    }
    return {
        services: payload.services,
        profiles,
        bundles: decodeReadyBundles(payload.bundles, serviceIDs) ?? [],
        scannedAt: typeof payload.scanned_at === 'string' ? payload.scanned_at : null,
        scanAgeSeconds: typeof payload.scan_age_seconds === 'number' ? payload.scan_age_seconds : null,
        dnsIdentityReady: payload.dns_identity_ready,
        mailHostname,
        mailDNSGuidance: payload.dns_identity_ready ? null : decodeMailDNSGuidance(payload.mail_dns_guidance),
        webmailCleanup: decodeWebmailCleanup(payload.webmail_cleanup),
    };
}

function parseHostMutationReadiness(value: unknown): HostMutationReadiness | null {
    if (!value || typeof value !== 'object') return null;
    const payload = value as Record<string, unknown>;
    if (typeof payload.ready !== 'boolean') return null;
    if (payload.ready) {
        return payload.code === undefined && payload.reason === undefined ? { ready: true } : null;
    }
    if (payload.code !== 'HOST_MUTATION_BUSY' && payload.code !== 'HOST_MUTATION_UNAVAILABLE') return null;
    if (
        payload.reason !== 'panel_operation_active'
        && payload.reason !== 'agent_mutation_active'
        && payload.reason !== 'host_lock_busy'
        && payload.reason !== 'package_manager_active'
        && payload.reason !== 'state_unverified'
    ) return null;
    return {
        ready: false,
        code: payload.code,
        reason: payload.reason,
    };
}

function readServiceVerificationState(): ServiceVerificationState {
    const verified: ServiceVerificationState = { unverified: false, baselineScannedAt: null, cause: unverifiedByAction };
    // typeof sessionStorage throws, too, when the browser blocks site data.
    const session = storageArea('session');
    if (!session) return verified;
    try {
        const value = JSON.parse(session.getItem(serviceVerificationStorageKey) ?? 'null') as Record<string, unknown> | null;
        if (!value || value.unverified !== true) return verified;
        return {
            unverified: true,
            baselineScannedAt: typeof value.baselineScannedAt === 'string' ? value.baselineScannedAt : null,
            // A record from before the cause was kept, or any other value,
            // keeps the action wording: the safer of the two claims.
            // Nedeni saklanmadan önceki kayıt işlem sözünü korur.
            cause: value.cause === 'read' ? { kind: 'read', error: null } : unverifiedByAction,
        };
    } catch {
        return verified;
    }
}

function persistServiceVerificationState(value: ServiceVerificationState) {
    const session = storageArea('session');
    if (!session) return;
    try {
        // Only the kind of cause is kept across a reload, not the answer.
        // Yeniden yüklemede yalnız nedenin türü saklanır, yanıt değil.
        if (value.unverified) session.setItem(serviceVerificationStorageKey, JSON.stringify({
            unverified: true, baselineScannedAt: value.baselineScannedAt, cause: value.cause.kind,
        }));
        else session.removeItem(serviceVerificationStorageKey);
    } catch {
        // Restricted storage must not bypass the in-memory safety lock.
        // Kısıtlı depolama, bellek içindeki güvenlik kilidini aşmamalıdır.
    }
}

// A tarball runtime installs from upstream (nodejs.org), not from distro
// packages — its install box lives in the version drawer, not the package
// dialog. Data-driven: "runtime with no packages" is exactly that set.
// Tarball runtime, dağıtım paketinden değil kaynağından (nodejs.org) kurulur —
// kurulum kutusu paket modalında değil sürüm çekmecesindedir. Veriden türer:
// "paketi olmayan runtime" tam olarak o kümedir.
const isTarballRuntime = (s: ManagedService) => s.kind === 'runtime' && !(s.packages && s.packages.length > 0);

// The copies a runtime's Versions button counts: the ones the panel installed;
// a runtime that is the distribution's own (Python) counts the one it found,
// which is the version its drawer lists and its offering names.
// Sürümler düğmesinin saydığı kopyalar; dağıtımın kendi çalışma ortamı bulduğunu sayar.
const versionCount = (s: ManagedService) => {
    const copies = s.instances ?? [];
    const managed = copies.filter((i) => i.managed).length;
    return managed > 0 || isTarballRuntime(s) ? managed : copies.length;
};

// "Nobody has looked" is its own row state, distinct from "we looked and it
// is not there". It reaches the screen from a server that has never been
// scanned — a fresh install, a restored host — and from a component this
// panel learned about after the last scan ran.
// "Kimse bakmadı", "baktık ve yok"tan ayrı bir satır durumudur.
const notChecked = (s: ManagedService) => s.is_installed === null;

// Requirement ROLE tokens (seat names — any member satisfies) and their
// localized labels. Shared by the row badges and the version drawer.
// Gereksinim ROL belirteçleri (koltuk adları — herhangi bir üye tatmin eder)
// ve yerel etiketleri. Satır rozetleri ile sürüm çekmecesinin ortak malı.
const REQ_ROLE_KEYS: Record<string, string> = {
    'web-server': 'services.role.webServer',
    'dns-server': 'services.role.dnsServer',
    'smtp-server': 'services.role.smtpServer',
    'imap-server': 'services.role.imapServer',
    'spam-filter': 'services.role.spamFilter',
    'kv-store': 'services.role.kvStore',
};

// Category display order + label key + section icon + icon tint. Each
// category renders as its own card; the colored icon chip is what makes the
// sections scannable at a glance in both themes.
// Kategori gösterim sırası + etiket anahtarı + bölüm ikonu + ikon rengi.
// Her kategori kendi kartı; renkli ikon rozeti bölümleri iki temada da tek
// bakışta taranabilir kılan şeydir.
// Ordered by necessity, not alphabet: the panel is authoritative DNS for its
// domains (D-009 — no DNS server, no domains), so DNS leads; then the hosting
// core (web, database, email), then hardening and extras.
// Alfabetik değil gereklilik sırası: panel domain'lerinin DNS otoritesidir
// (D-009 — DNS yoksa domain yok), bu yüzden DNS başta; sonra barındırma
// çekirdeği (web, veritabanı, e-posta), sonra sertleştirme ve ekstralar.
const categoryOrder: { id: string; labelKey: string; icon: LucideIcon; tint: string }[] = [
    { id: 'dns', labelKey: 'services.cat.dns', icon: Network, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'web', labelKey: 'services.cat.web', icon: Globe, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'database', labelKey: 'services.cat.database', icon: Database, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'email', labelKey: 'services.cat.email', icon: Mail, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'security', labelKey: 'services.cat.security', icon: Shield, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'cache', labelKey: 'services.cat.cache', icon: Zap, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'ftp', labelKey: 'services.cat.ftp', icon: FolderUp, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'monitoring', labelKey: 'services.cat.monitoring', icon: Activity, tint: 'bg-surface-2 text-fg-muted' },
    { id: 'system', labelKey: 'services.cat.system', icon: Clock, tint: 'bg-surface-2 text-fg-muted' },
    // alpha.119: the administrator-only toolchains (Go, Rust); the server never offers them to a customer.
    { id: 'devtools', labelKey: 'services.cat.devtools', icon: Wrench, tint: 'bg-surface-2 text-fg-muted' },
];

interface ServiceListProps {
    onSelectConfig: (path: string) => void;
    onManageService?: (serviceId: string, versions: string[]) => void;
}

// A cached scan keeps the page instant. Revalidate it in the background when
// it is older than this, and always scan on the first visit after installation.
// Önbellekteki tarama sayfayı anında açar. Bu süreden eskiyse arka planda
// doğrula; kurulumdan sonraki ilk ziyarette ise mutlaka tara.
const AUTO_SCAN_MAX_AGE_SECONDS = 300;

// The refusals that mean a change holds the server (or began during the
// check): not a failed check (D-032 rule 4).
// Bir değişikliğin sunucuyu tuttuğunu söyleyen retler; kontrol hatası değildir.
const SCAN_HELD_CODES = new Set(['server_setup_busy', 'service_operation_busy']);

// A service's optional managed vendor repository (e.g. PGDG for PostgreSQL).
// When available+enabled, the install dialog offers a specific major version.
// Bir servisin isteğe bağlı yönetilen vendor deposu (örn. PostgreSQL için PGDG).
// Mevcut+etkinse, kurulum modalı belirli bir major sürüm sunar.

// A row whose record did not change keeps its object (alpha.125), so a check
// that ran in the background redraws only the rows whose state it changed.
// Kaydı değişmeyen satır nesnesini korur; yalnız değişen satırlar yenilenir.
function keepUnchangedRows(previous: ManagedService[], next: ManagedService[]): ManagedService[] {
    const before = new Map(previous.map((row) => [row.id, row]));
    let same = previous.length === next.length;
    const merged = next.map((row, index) => {
        const old = before.get(row.id);
        if (old && JSON.stringify(old) === JSON.stringify(row)) {
            if (previous[index] !== old) same = false;
            return old;
        }
        same = false;
        return row;
    });
    return same ? previous : merged;
}

// unknownCategories returns a card definition for every category present in
// the data but missing from categoryOrder above, so nothing can be silently
// dropped. The label falls back to the raw category id — honest and obviously
// unfinished, which is exactly the signal that the id belongs in categoryOrder
// with a proper label and icon.
// unknownCategories, veride bulunup yukarıdaki categoryOrder'da olmayan her
// kategori için bir kart tanımı döndürür; böylece hiçbir şey sessizce
// düşmez. Etiket ham kategori id'sine düşer — dürüst ve bariz biçimde
// yarım; ki bu da o id'nin düzgün bir etiket ve ikonla categoryOrder'a
// girmesi gerektiğinin işaretidir.
function unknownCategories(list: ManagedService[]) {
    const known = new Set(categoryOrder.map((c) => c.id));
    const extra: string[] = [];
    for (const s of list) {
        if (s.category && !known.has(s.category) && !extra.includes(s.category)) extra.push(s.category);
    }
    return extra.map((id) => ({ id, labelKey: id, icon: Boxes, tint: 'bg-surface-2 text-fg-muted' }));
}

// Services grouped into per-category cards (Claude Design'dan uyarlandı).
// Status comes straight from managed-services (the reliable source:
// "active (running)" vs "inactive (dead)"), not the wrapper-unit endpoint
// that misreports.
//
// Servisler kategori başına kartlar halinde. Durum doğrudan
// managed-services'ten gelir (güvenilir kaynak), yanlış raporlayan
// wrapper-unit uç noktasından değil.
export function ServiceList({ onManageService }: ServiceListProps) {
    const { t, locale } = useI18n();
    const navigate = useNavigate();
    const location = useLocation();
    const componentOperation = useComponentOperation();
    const { startInstall, catalogSnapshot } = componentOperation;
    const [services, setServices] = useState<ManagedService[]>([]);
    const [profiles, setProfiles] = useState<ManagedMailProfile[]>([]);
    const [bundles, setBundles] = useState<ReadyBundle[]>([]);
    const [bundleTarget, setBundleTarget] = useState<ReadyBundle | null>(null);
    const [webmailCleanup, setWebmailCleanup] = useState<WebmailCleanupRecord | null>(null);
    const [profileRepair, setProfileRepair] = useState(false);
    // A mail bundle whose chip says Install opens the dialogue in its install
    // form, even when the Panel calls the profile partial only because an
    // installed bundle shares its parts (alpha.95 review).
    // Kur diyen posta çipi pencereyi kurulum biçiminde açar.
    const [profileFreshInstall, setProfileFreshInstall] = useState(false);
    const webmailProblem = webmailReportsProblem(profiles);
    const [scannedAt, setScannedAt] = useState<string | null>(null);
    // Counts the scans this page has received. The firewall banner reads its
    // state again with each, so it does not keep an Agent error the scan no
    // longer shows (sixteenth record, O5).
    // Bu sayfanin aldigi taramalari sayar; guvenlik duvari bandi her birinde
    // durumunu yeniden okur.
    const [scanRound, setScanRound] = useState(0);
    const [dnsIdentityReady, setDNSIdentityReady] = useState(false);
    const [mailHostname, setMailHostname] = useState<MailHostnameIdentity | null>(null);
    const [mailDNSGuidance, setMailDNSGuidance] = useState<MailDNSGuidance | null>(null);
    const serverSetup = useServerSetup();
    // A server whose guided setup has finished (or is being extended, with no
    // run active) adds mail through setup, so mail gets setup's steps and
    // checks: public DNS of the mail host name, the trusted certificate and its
    // renewal, reverse DNS and port 25 (2026-10-16).
    // Kurulumu bitmis sunucuda posta kurulum uzerinden eklenir.
    const setupSnapshot = serverSetup?.snapshot ?? null;
    const mailThroughSetup = !!setupSnapshot && !['running', 'waiting'].includes(setupSnapshot.status)
        && (setupSnapshot.status === 'ready' || setupSnapshot.extension === true);
    const [hostMutationReadiness, setHostMutationReadiness] = useState<HostMutationReadiness | null>(null);
    const [loading, setLoading] = useState(true);
    const [scanning, setScanning] = useState(false);
    // Opening this page runs a host-wide check when the cache is missing or
    // stale — this IS the inventory page, and looking is what it is for. But
    // an automatic check that fails leaves the list saying "not checked yet"
    // with no trace of the attempt, which reads as "nobody has pressed the
    // button" rather than "the panel tried and could not reach the host".
    // The distinction is the operator's next move, so the page keeps it.
    // Bu sayfayı açmak, önbellek yoksa ya da bayatsa sistem geneli bir kontrol
    // çalıştırır — burası envanter sayfasıdır, bakmak zaten işidir. Ama
    // başarısız otomatik kontrol, listeyi denemeden hiç iz bırakmadan "henüz
    // bakılmadı"da bırakır; bu da "kimse düğmeye basmadı" gibi okunur, oysa
    // doğrusu "panel denedi ve makineye ulaşamadı"dır. Fark operatörün bir
    // sonraki hamlesidir; sayfa onu saklar.
    const [autoCheckFailed, setAutoCheckFailed] = useState(false);
    const [busy, setBusy] = useState<string | null>(null);
    // alpha.125: a scan no longer holds the server's change lock, so a change
    // can start while a scan's answer is on its way. Each change moves this
    // count; a scan answer that started before it is not applied (the
    // change's own refresh brings the state after it).
    // Tarama sürerken başlayan değişiklikten önceki tarama yanıtı uygulanmaz.
    const changeEpochRef = useRef(0);
    const runningOperation = componentOperation.operation;
    useEffect(() => {
        if (busy !== null || runningOperation !== null) changeEpochRef.current += 1;
    }, [busy, runningOperation]);
    // What a start, stop or restart ended with when it is not "done": a
    // verified failure or an unknown result, with the service's own line. It
    // stays above the list until it is closed or another action is taken.
    // Bir başlat, durdur ya da yeniden başlat işleminin "yapıldı" olmayan
    // sonucu; kapatılana ya da başka bir işlem yapılana dek listenin üstünde.
    const [actionOutcome, setActionOutcome] = useState<ApiError | null>(null);
    const [installTarget, setInstallTarget] = useState<ManagedService | null>(null);
    const [profileTarget, setProfileTarget] = useState<ManagedMailProfile | null>(null);
    const [uninstallTarget, setUninstallTarget] = useState<ManagedService | null>(null);
    const [pendingAction, setPendingAction] = useState<PendingComponentAction | null>(null);
    const [verification, setVerification] = useState<ServiceVerificationState>(readServiceVerificationState);
    const latestScannedAtRef = useRef<string | null>(null);
    const stateUnverified = verification.unverified;
    // The same flag, set the moment it changes rather than on the next
    // render: a gate read between two bundle steps sees a flag set a moment
    // ago (alpha.94 review item 1).
    // Aynı bayrak, bir sonraki çizimde değil değiştiği anda kurulur.
    const stateUnverifiedRef = useRef(verification.unverified);

    const markStateUnverified = (cause: UnverifiedCause = unverifiedByAction) => {
        stateUnverifiedRef.current = true;
        setVerification((previous) => {
            const next: ServiceVerificationState = {
                unverified: true,
                baselineScannedAt: previous.unverified ? previous.baselineScannedAt : scannedAt,
                cause: previous.unverified && previous.cause.kind === 'action' ? previous.cause : cause,
            };
            persistServiceVerificationState(next);
            return next;
        });
    };

    const clearStateUnverified = () => {
        const next: ServiceVerificationState = { unverified: false, baselineScannedAt: null, cause: unverifiedByAction };
        stateUnverifiedRef.current = false;
        persistServiceVerificationState(next);
        setVerification(next);
    };

    const applySnapshot = (value: unknown, source: 'load' | 'scan'): boolean => {
        const snapshot = parseManagedServicesSnapshot(value);
        if (!snapshot) return false;
        if (source === 'scan' && snapshot.scannedAt === null) return false;
        if (source === 'scan') setScanRound((round) => round + 1);

        const currentScannedAt = latestScannedAtRef.current;
        const currentTimestamp = Date.parse(currentScannedAt || '');
        const nextTimestamp = Date.parse(snapshot.scannedAt || '');
        if (
            Number.isFinite(currentTimestamp)
            && (
                !Number.isFinite(nextTimestamp)
                || nextTimestamp < currentTimestamp
                || (source === 'load' && nextTimestamp === currentTimestamp)
            )
        ) {
            return true;
        }
        latestScannedAtRef.current = snapshot.scannedAt;
        // The sidebar badge reads this. Publishing from the single place this
        // page accepts a payload means the badge cannot disagree with the
        // rows below it, and cannot lag them by a page load either.
        // Kenar çubuğu rozeti bunu okur. Bu sayfanın yükü kabul ettiği tek
        // yerden yayınlamak, rozetin altındaki satırlarla çelişmemesini ve
        // onlardan bir sayfa yüklemesi geride kalmamasını sağlar.
        publishComponentCensus(snapshot.services);
        setServices((previous) => keepUnchangedRows(previous, snapshot.services));
        setProfiles(snapshot.profiles);
        setBundles(snapshot.bundles);
        setWebmailCleanup(snapshot.webmailCleanup);
        setScannedAt(snapshot.scannedAt);
        setDNSIdentityReady(snapshot.dnsIdentityReady);
        setMailHostname(snapshot.mailHostname);
        setMailDNSGuidance(snapshot.mailDNSGuidance);

        // A cached load may still be the exact pre-mutation snapshot retained
        // after an atomic scan failure. Only a fresh scan, or a load carrying
        // a newer scan token, may release the mutation lock.
        // Önbellek yüklemesi, atomik tarama hatasından sonra korunan mutasyon
        // öncesi snapshot'ın aynısı olabilir. Kilidi yalnız taze tarama veya
        // daha yeni tarama belirteci taşıyan yükleme açabilir.
        const loadProvesNewState =
            source === 'load' &&
            snapshot.scannedAt !== null &&
            snapshot.scannedAt !== verification.baselineScannedAt;
        if (source === 'scan' || !stateUnverified || loadProvesNewState) clearStateUnverified();
        return true;
    };

    const handleStateRefreshFailure = (error: ApiError) => {
        markStateUnverified();
        showToast('error', apiErrorText(error, t, 'services.actionFailed'));
    };
    // One list (alpha.122, owner's Boston screens: "why can't phpPgAdmin be
    // installed separately?"): every offered component is shown in its
    // category, installed ones first, every category open on the first visit.
    // The installed-only view of D-010 hid the very rows other screens sent
    // the owner to (vsftpd, Fail2ban, ClamAV, phpPgAdmin). A category the
    // viewer folds stays folded for that viewer; nothing else is remembered.
    // Tek liste: her bileşen kendi bölümünde, kurulular önce; ilk ziyarette
    // her bölüm açık. Katlanan bölüm yalnız o tarayıcıda hatırlanır.
    const collapsedKey = 'celikpanel.components.collapsed';
    const [collapsed, setCollapsedState] = useState<Set<string>>(() => {
        try {
            const stored: unknown = JSON.parse(localStorage.getItem(collapsedKey) ?? '[]');
            return new Set(Array.isArray(stored) ? stored.filter((id): id is string => typeof id === 'string') : []);
        } catch {
            return new Set();
        }
    });
    const setCollapsed = (next: Set<string> | ((prev: Set<string>) => Set<string>)) => setCollapsedState((prev) => {
        const value = typeof next === 'function' ? next(prev) : next;
        try {
            localStorage.setItem(collapsedKey, JSON.stringify([...value]));
        } catch {
            /* private mode / kısıtlı depolama — katlama yine değişir */
        }
        return value;
    });
    // ?component=<id> opens this page at one component (alpha.114: another
    // page's "Install X" leads to X's own row, not to the top of a long list):
    // the search is filled with its id.
    // ?component=<id> sayfayi o bilesenin satirinda acar.
    const linkedComponent = new URLSearchParams(location.search).get('component');
    const [query, setQuery] = useState(() => linkedComponent ?? '');

    const loadHostMutationReadiness = async (): Promise<boolean> => {
        try {
            const response = await fetch('/api/v1/host-mutation-readiness', {
                cache: 'no-store',
            });
            if (!response.ok) {
                setHostMutationReadiness({
                    ready: false,
                    code: 'HOST_MUTATION_UNAVAILABLE',
                    reason: 'state_unverified',
                });
                return false;
            }
            const readiness = parseHostMutationReadiness(await response.json());
            if (!readiness) {
                setHostMutationReadiness({
                    ready: false,
                    code: 'HOST_MUTATION_UNAVAILABLE',
                    reason: 'state_unverified',
                });
                return false;
            }
            setHostMutationReadiness(readiness);
            return readiness.ready;
        } catch {
            setHostMutationReadiness({
                ready: false,
                code: 'HOST_MUTATION_UNAVAILABLE',
                reason: 'state_unverified',
            });
            return false;
        }
    };

    // A change made anywhere else (the dashboard, the setup, a component's own
    // page) reaches this list without a refresh. This screen's own changes
    // announce themselves to the others and skip their own echo. It only reads.
    // Başka yerde yapılan değişiklik bu listeye yenilemesiz ulaşır; buradaki
    // değişiklikler başkalarına duyurulur, kendi yankısı atlanır. Yalnız okur.
    const announcingOwnChange = useRef(false);
    const announceComponentsChanged = () => {
        announcingOwnChange.current = true;
        try { invalidate('components'); } finally { announcingOwnChange.current = false; }
    };
    useInvalidation(['components'], () => {
        if (announcingOwnChange.current) return;
        void quietReread();
    });

    useEffect(() => {
        void loadServices();
        // alpha.125: the readiness re-read pauses while the tab is hidden.
        // Gizli sekmede hazırlık yeniden okunmaz.
        return startVisibleReads(loadHostMutationReadiness, 5000, { setInterval: (callback, ms) => setInterval(callback, ms) as unknown as number, clearInterval: (id) => clearInterval(id) }, { immediate: true });
    }, []);
    // The stored records are read again while the tab is visible (fix round 4 of S3: the database tool's entry follows
    // its door by itself; quietReread).
    const quiet = useRef<() => unknown>(() => undefined);
    useEffect(() => startFollowing(() => quiet.current()), []);
    // The person's own operation is shown by its own window only (fix round 4 of S3): the readiness banner below,
    // which would call it "another" operation, waits until a readiness read after that window. The controls stay held
    // as before, and a real second operation is still refused.
    const ownOperation = componentOperation.locked && !componentOperation.checking;
    const [afterOwn, setAfterOwn] = useState(false);
    useEffect(() => {
        if (ownOperation) setAfterOwn(true);
        else if (afterOwn) void loadHostMutationReadiness().finally(() => setAfterOwn(false));
    }, [ownOperation]);

    // The operation controller keeps the panel locked through its mandatory
    // post-install scan. Consume that exact fresh snapshot before the overlay
    // is removed instead of racing it with another independent load.
    // İşlem denetleyicisi, zorunlu kurulum sonrası tarama boyunca paneli kilitli
    // tutar. Overlay'i kaldırmadan önce, başka bağımsız yüklemeyle yarıştırmak
    // yerine bu kesin taze snapshot'ı kullan.
    useLayoutEffect(() => {
        if (!catalogSnapshot) return;
        if (!applySnapshot(catalogSnapshot, 'scan')) {
            markStateUnverified();
            showToast('error', t('services.scanFailed'));
        }
        setLoading(false);
    }, [catalogSnapshot]);

    // The Dashboard's Ready bundles card opens this page at its bundles
    // (alpha.94): every category is opened so each strip is visible, and the
    // list is scrolled to and focused once.
    // Panel'in Hazır paketler kartı bu sayfayı paketlerde açar.
    // The old address of the mail stacks (#mail-stacks, in bookmarks and
    // older links) is an alias: it scrolls to the email strip.
    // Eski posta yığınları adresi bir takma addır: e-posta şeridine kaydırır.
    const bundlesFocusedRef = useRef(false);
    useLayoutEffect(() => {
        if ((location.hash !== '#bundles' && location.hash !== '#mail-stacks') || loading || bundles.length === 0 || bundlesFocusedRef.current) return;
        const list = document.getElementById('bundles');
        if (!list) return;
        bundlesFocusedRef.current = true;
        setCollapsed(new Set());
        const target = location.hash === '#mail-stacks'
            ? (document.querySelector('[data-bundle-strip="email"]') as HTMLElement | null) ?? list
            : list;
        target.scrollIntoView({ block: 'start' });
        list.focus({ preventScroll: true });
    }, [loading, location.hash, bundles.length]);

    // Client-side filter: text search over name/description/id plus the
    // "hide not installed" switch. A live search overrides collapse so
    // matches are never hidden inside a folded group.
    // İstemci tarafı filtre: ad/açıklama/id üzerinde arama + "kurulu
    // olmayanları gizle" anahtarı. Aktif arama katlamayı geçersiz kılar;
    // eşleşme katlanmış grup içinde saklı kalmaz.
    const q = query.trim().toLowerCase();
    // The desktop version column comes back only when the package database
    // gave at least one installed component a version (alpha.97, D-036);
    // otherwise the version stays under the description, as in alpha.95, and
    // there is no column of empty cells.
    // Masaüstü sürüm sütunu yalnız en az bir kurulu bileşenin paket sürümü
    // biliniyorsa döner; yoksa sürüm açıklamanın altında kalır.
    const versionColumn = services.some((s) => packageVersionFacts(s) !== null);
    // alpha.120: the open security emergencies, read only to badge their rows;
    // the steps themselves are on the component's own page. Reading never
    // starts anything; an unread list shows no badge.
    // Açık acil durumlar yalnız satır rozeti için okunur; okumak hiçbir şey başlatmaz.
    const emergencies = useRemote(SECURITY_EMERGENCIES_URL, decodeEmergencyList);
    const emergencyRows = emergencies.remote.state === 'known' ? rowsWithOpenEmergency(emergencies.remote.value) : new Set<string>();
    // Every offered component, installed ones first within each category
    // (alpha.122); a component nobody has checked sits between the two, since
    // it is not known to be absent. The search reads every row.
    // Her bileşen; bölüm içinde kurulular önce, bakılmamışlar arada. Arama her satırı okur.
    const installedRank = (s: ManagedService) => (s.is_installed === true ? 0 : s.is_installed === null ? 1 : 2);
    const listed = services.filter(listedOnThisServer);
    const filtered = listed
        .filter((s) => q === '' || `${componentName(s, t)} ${s.name} ${s.description} ${componentDescription(s, t)} ${s.id}`.toLowerCase().includes(q))
        .sort((a, b) => installedRank(a) - installedRank(b));
    // The engines a mail setup installs (from the Panel's mail bundles): not
    // installed, their row points to the mail setup in the email category
    // instead of installing one part of it on its own.
    // Posta kurulumunun kurduğu motorlar: satırları tek parça kurmak yerine posta kurulumuna yönlendirir.
    const mailSetupParts = new Set(bundles.filter((bundle) => bundle.action_route === 'mail_profile').flatMap((bundle) => bundle.components));
    const showMailSetup = () => {
        setCollapsed((prev) => { const next = new Set(prev); next.delete('email'); return next; });
        window.requestAnimationFrame?.(() => document.querySelector('[data-bundle-strip="email"]')?.scrollIntoView({ block: 'start' }));
    };

    // A server nobody has looked at yet: every row is unknown. This is the
    // ordinary first state of a fresh or restored host, not a fault, so it
    // gets a plain explanation and the check itself — not an alarm.
    // Henüz kimsenin bakmadığı sunucu: her satır bilinmiyor. Taze ya da geri
    // yüklenmiş makinenin olağan ilk durumudur; alarm değil, düz bir açıklama
    // ve bakma eyleminin kendisi verilir.
    const hostNeverChecked = services.length > 0 && services.every(notChecked);

    const toggleGroup = (cat: string) =>
        setCollapsed((prev) => {
            const next = new Set(prev);
            next.has(cat) ? next.delete(cat) : next.add(cat);
            return next;
        });
    const visibleCats = () => categoryOrder.filter(({ id }) => filtered.some((s) => s.category === id));
    const collapseAll = () => setCollapsed(new Set(visibleCats().map((c) => c.id)));
    const expandAll = () => setCollapsed(new Set());

    // Load the cached snapshot first so returning visits stay instant. A
    // missing or stale snapshot is then revalidated through a conditional
    // scan: the backend coalesces StrictMode, multiple tabs and simultaneous
    // page opens into at most one host-wide probe.
    // Önce önbellekteki snapshot'ı yükle; geri dönen ziyaretler anında açılsın.
    // Eksik veya bayat snapshot daha sonra koşullu taramayla doğrulanır:
    // backend StrictMode'u, çoklu sekmeleri ve eşzamanlı açılışları en fazla
    // tek sistem geneli yoklamada birleştirir.
    const loadServices = async (
        { markUnverifiedOnFailure = true }: { markUnverifiedOnFailure?: boolean } = {},
    ): Promise<boolean> => {
        // A failed read: no action was sent here. A caller that sent one marks
        // it after this, and the action's wording wins.
        // Başarısız okuma: burada işlem gönderilmedi. İşlem gönderen çağıran
        // bundan sonra işaretler; işlem sözü kazanır.
        const failVerification = (error: ApiError | null = null): false => {
            if (markUnverifiedOnFailure) markStateUnverified({ kind: 'read', error });
            return false;
        };
        setLoading(true);
        try {
            const res = await fetch('/api/v1/managed-services');
            // A stored record the server cannot verify is not a failed read
            // to report: the page replaces it with its own conditional check
            // below, as it does a stale one (D-032, 2026-10-15). Any other
            // refusal is reported.
            // Sunucunun doğrulayamadığı kayıtlı kayıt bildirilecek bir okuma
            // hatası değildir: sayfa onu, bayat kayıt gibi, aşağıdaki koşullu
            // kontrolüyle kendisi yeniler.
            let storedScannedAt: string | null = null;
            if (!res.ok) {
                const error = await readApiError(res);
                if (error.code !== 'SERVICE_STATE_UNVERIFIED') {
                    showToast('error', apiErrorText(error, t));
                    return failVerification(error);
                }
            } else {
                const data: unknown = await res.json();
                const snapshot = parseManagedServicesSnapshot(data);
                if (!snapshot || !applySnapshot(data, 'load')) {
                    showToast('error', t('services.scanFailed'));
                    return failVerification();
                }

                // The server's own age of the scan decides, as it does for the
                // conditional scan, so the browser's clock is not compared with
                // the server's; a negative age (a stamp after the server's clock)
                // is not fresh there either. An older server sends no age: then
                // the stamp is compared with this browser's clock as before.
                // Taramanın sunucunun kendi saatiyle yaşı karar verir (koşullu
                // taramada olduğu gibi); tarayıcı saati sunucununkiyle
                // karşılaştırılmaz. Eksi yaş orada da taze değildir. Eski sunucu
                // yaş göndermez: o zaman damga eskisi gibi tarayıcı saatiyle
                // karşılaştırılır.
                const scannedTimestamp = Date.parse(snapshot.scannedAt ?? '');
                const cacheIsStale = snapshot.scanAgeSeconds !== null
                    ? snapshot.scanAgeSeconds < 0 || snapshot.scanAgeSeconds > AUTO_SCAN_MAX_AGE_SECONDS
                    : !Number.isFinite(scannedTimestamp)
                        || Date.now() - scannedTimestamp > AUTO_SCAN_MAX_AGE_SECONDS * 1000;
                if (!cacheIsStale) return true;
                storedScannedAt = snapshot.scannedAt;
            }

            // Keep a valid cached page visible while it is refreshed. A fresh
            // install has no trusted observation yet, so retain the loader
            // until the first scan completes instead of briefly claiming that
            // every catalogue item is not installed.
            // Geçerli önbelleği yenilerken sayfada tut. Taze kurulumda henüz
            // güvenilir gözlem yoktur; bütün katalog yanlışlıkla "kurulu değil"
            // görünmesin diye ilk tarama bitene dek yükleyiciyi koru.
            if (storedScannedAt !== null) setLoading(false);
            setScanning(true);
            // A toast is the wrong home for this: it leaves the screen while
            // the state it explains stays. The banner below outlives it.
            // Bunun yeri bir toast değildir: açıkladığı durum kalırken kendisi
            // ekrandan gider. Aşağıdaki şerit ondan uzun yaşar.
            const failAutoCheck = (error: ApiError | null = null): false => {
                setAutoCheckFailed(true);
                return failVerification(error);
            };
            const epoch = changeEpochRef.current;
            try {
                const scanResponse = await fetch(
                    `/api/v1/managed-services/scan?max_age_seconds=${AUTO_SCAN_MAX_AGE_SECONDS}`,
                    { method: 'POST', cache: 'no-store' },
                );
                if (!scanResponse.ok) {
                    const error = await readApiError(scanResponse);
                    // A change holds the server (or began during the check):
                    // the stored list stays on screen, nothing failed, and
                    // the change's own refresh brings the new state (D-032
                    // rule 4, alpha.125).
                    // Bir değişiklik sunucuyu tutuyor: kayıtlı liste kalır.
                    if (storedScannedAt !== null && SCAN_HELD_CODES.has(error.code ?? '')) return true;
                    showToast('error', apiErrorText(error, t, 'services.scanFailed'));
                    return failAutoCheck(error);
                }
                const refreshed: unknown = await scanResponse.json();
                if (epoch !== changeEpochRef.current) return true;
                if (!applySnapshot(refreshed, 'scan')) {
                    showToast('error', t('services.scanFailed'));
                    return failAutoCheck();
                }
            } catch {
                showToast('error', t('services.scanFailed'));
                return failAutoCheck();
            } finally {
                setScanning(false);
            }
            return true;
        } catch {
            showToast('error', t('common.error'));
            return failVerification();
        } finally {
            setLoading(false);
        }
    };

    // Reads the stored component records again without the loader, the scan or
    // a warning: the list on screen stays until the answer replaces it, and an
    // unreadable answer leaves it as it was.
    // Kayıtlı bileşen kayıtlarını yükleyici, tarama ya da uyarı olmadan yeniden
    // okur; okunamayan yanıt listeyi olduğu gibi bırakır.
    const quietReread = async (): Promise<void> => {
        const epoch = changeEpochRef.current;
        const stored = await readQuietly('/api/v1/managed-services');
        if (stored === null) return;
        applySnapshot(stored, 'load');
        // The database tool's block (its door, its firewall note) is read live with the stored records, so it is
        // taken from the same stored scan too (fix round 4 of S3); a change of this page's own wins.
        const tool = parseManagedServicesSnapshot(stored)?.services.find((s) => s.id === 'dbmanager');
        if (tool && epoch === changeEpochRef.current) setServices((previous) => previous.map((s) => (s.id === 'dbmanager' ? { ...s, dbmanager: tool.dbmanager } : s)));
    };
    // Not while a change holds the page: its own refresh brings the new state.
    quiet.current = componentOperation.locked ? () => undefined : quietReread;

    const scan = async (): Promise<boolean> => {
        setScanning(true);
        setAutoCheckFailed(false);
        const epoch = changeEpochRef.current;
        try {
            const res = await fetch('/api/v1/managed-services/scan', {
                method: 'POST',
                cache: 'no-store',
            });
            // Rescan only reads: a failure is a failed read, never an action
            // that may have completed.
            // Yeniden tarama yalnız okur: başarısızlığı okunamamadır, tamamlanmış
            // olabilecek bir işlem değildir.
            if (!res.ok) {
                const error = await readApiError(res);
                showToast('error', apiErrorText(error, t, 'services.scanFailed'));
                markStateUnverified({ kind: 'read', error });
                return false;
            }
            const data: unknown = await res.json();
            // A change started after this check: its own refresh wins.
            if (epoch !== changeEpochRef.current) return true;
            if (!applySnapshot(data, 'scan')) {
                showToast('error', t('services.scanFailed'));
                markStateUnverified({ kind: 'read', error: null });
                return false;
            }
            announceComponentsChanged();
            return true;
        } catch {
            showToast('error', t('services.scanFailed'));
            markStateUnverified({ kind: 'read', error: null });
            return false;
        } finally {
            setScanning(false);
        }
    };

    // Version drawers open per runtime row (B3b). Independent of category
    // collapse: a drawer is row detail, not a group.
    // Sürüm çekmeceleri runtime satırı başına açılır (B3b). Kategori
    // katlamasından bağımsız: çekmece grup değil, satır ayrıntısıdır.
    const [openDrawers, setOpenDrawers] = useState<Set<string>>(new Set());
    const toggleDrawer = (id: string) =>
        setOpenDrawers((prev) => {
            const next = new Set(prev);
            next.has(id) ? next.delete(id) : next.add(id);
            return next;
        });

    // Install a not-yet-installed catalogue service on demand. The agent
    // installs exactly the whitelisted packages for this id, then enables the
    // unit. This is the one-click install the VPN page (and others) point to.
    // Kurulu-olmayan bir katalog servisini talep üzerine kur. Agent bu id
    // için yalnız beyaz-listedeki paketleri kurar, sonra unit'i etkinleştirir.
    // Actual install, run after the confirmation modal. The agent installs
    // exactly the whitelisted packages for this id, then enables the unit.
    // Gerçek kurulum, onay modalından sonra koşar. Agent bu id için yalnız
    // beyaz-listedeki paketleri kurar, sonra unit'i etkinleştirir.
    const doInstall = async (service: ManagedService, pkg?: string, confirmed: string[] = [], together: string[] = [], phpVersion = '') => {
        if (stateUnverified) {
            showToast('error', t('services.stateUnverifiedHint'));
            return;
        }
        setInstallTarget(null);
        await startInstall({
            serviceId: service.id,
            name: componentName(service, t),
            ...(pkg ? { package: pkg } : {}),
            // alpha.124 (D-045 follow-up): the requirements confirmed in the
            // window are installed first, in one operation on the server;
            // a PHP tool runs on the PHP version chosen there.
            ...(together.length > 0 ? { operationKind: 'service_install_together' as const, installTogether: together, package: togetherQualifier(together) } : {}),
            ...(phpVersion ? { phpVersion } : {}),
            // alpha.105: what the install brings is checked again on the
            // server against what the owner confirmed (Roundcube is a
            // verified tarball, not a package install).
            ...(service.id !== 'roundcube' ? { checkInstalls: true, confirmInstalls: confirmed } : {}),
        });
    };

    // Remove an installed service: stop + disable + purge via the agent, then
    // rescan. Shrinks the attack surface back down — the mirror of install.
    // The dialog stays OPEN through the request (B3d): a refusal renders its
    // evidence — who blocks — right where the decision is being made. It used
    // to close first, so a 409 could only flash as a toast.
    // Kurulu bir servisi kaldır: agent ile durdur + devre dışı + purge, sonra
    // yeniden tara. Saldırı yüzeyini geri küçültür — kurulumun aynası.
    // Modal istek boyunca AÇIK kalır (B3d): ret, kanıtını — kimin
    // engellediğini — kararın verildiği yerde çizer. Eskiden önce kapanıyordu;
    // 409 ancak toast olarak parlayıp sönebiliyordu.
    const [uninstallError, setUninstallError] = useState<ApiError | null>(null);
    // alpha.123: the server-side removal's current step. / Sunucudaki kaldırmanın adımı.
    const [removalProgress, setRemovalProgress] = useState('');
    const [retryCleanup, setRetryCleanup] = useState(false);
    const [cleanupAttempt, setCleanupAttempt] = useState<'initial' | 'retry' | null>(null);
    const openUninstallDialog = (service: ManagedService) => {
        setUninstallTarget(service);
        setUninstallError(null);
        setRetryCleanup(false);
        setCleanupAttempt(null);
    };
    // The row's remove button asks which version first when a runtime has
    // several (alpha.106, owner's question on Frankfurt: "which version would
    // it remove?"); one version, or none, goes straight to the removal, whose
    // title names it.
    // Birden çok sürümde satırın kaldır düğmesi önce hangi sürüm olduğunu sorar.
    const [versionChoice, setVersionChoice] = useState<ManagedService | null>(null);
    const [versionRemoveRequest, setVersionRemoveRequest] = useState<{ serviceId: string; version: string; token: number } | null>(null);
    const openRemovalFlow = (service: ManagedService) => {
        setUninstallTarget(null);
        if (removableVersions(service).length > 1) {
            setVersionChoice(service);
            return;
        }
        openUninstallDialog(service);
    };
    const removeComponentById = (id: string) => {
        const target = services.find((candidate) => candidate.id === id);
        setUninstallTarget(null);
        if (target && target.is_installed === true) openRemovalFlow(target);
    };
    const chooseVersionRemoval = (service: ManagedService, version: string) => {
        setVersionChoice(null);
        setOpenDrawers((prev) => new Set(prev).add(service.id));
        setVersionRemoveRequest({ serviceId: service.id, version, token: Date.now() });
    };
    const openWebmailCleanupDialog = (service: ManagedService) => {
        setUninstallTarget(service);
        setUninstallError(null);
        setRetryCleanup(true);
        setCleanupAttempt(null);
    };
    // When the row offers the leftovers cleanup: the Panel's record says so.
    // Since alpha.96 the Panel folds the webmail profile's last attempt into
    // that record (the newer of the Roundcube entry and the webmail attempt
    // decides), so a later clean removal ends an offer a failed webmail
    // attempt raised. Otherwise the cleanup is reached from Roundcube's own
    // page, which opens this page with ?cleanup=roundcube.
    // Satır temizliği yalnız Panel kaydı varken sunar; kayıt Roundcube girdisi
    // ile webmail denemesinin yenisidir. Yoksa Roundcube'un kendi sayfası bu
    // sayfayı ?cleanup=roundcube ile açar.
    const webmailCleanupOffered = webmailCleanup !== null;
    const webmailCleanupNote: 'removal' | 'install' = webmailCleanup === 'removal_incomplete' ? 'removal' : 'install';
    const cleanupLinkRef = useRef(false);
    useEffect(() => {
        if (cleanupLinkRef.current || loading || !new URLSearchParams(location.search).has('cleanup')) return;
        if (new URLSearchParams(location.search).get('cleanup') !== 'roundcube') return;
        const roundcube = services.find((service) => service.id === 'roundcube');
        cleanupLinkRef.current = true;
        if (roundcube && roundcube.is_installed === false) {
            openWebmailCleanupDialog(roundcube);
        } else {
            // The link never ends silently: webmail is installed (or not on
            // this server's list), so there are no leftovers to clean; say
            // so and what to do instead (alpha.114).
            // Baglanti sessiz bitmez: temizlenecek kalinti yoksa soyler.
            showToast('info', t('services.cleanupWebmailNotNeeded'));
        }
        // The link has done its work: the address loses ?cleanup so a reload
        // does not open the confirmation again (alpha.96). Replace, not push.
        // Bağlantı işini yaptı: yeniden yükleme onayı tekrar açmasın diye
        // adresten ?cleanup kaldırılır.
        const remaining = new URLSearchParams(location.search);
        remaining.delete('cleanup');
        const query = remaining.toString();
        navigate(location.pathname + (query ? `?${query}` : '') + location.hash, { replace: true });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [loading, location.search, services]);
    const closeUninstallDialog = () => {
        setUninstallTarget(null);
        setUninstallError(null);
        setRetryCleanup(false);
        setCleanupAttempt(null);
    };
    // also: the engine's own web admin tools the owner left ticked (alpha.118);
    // removed one by one only after the engine's removal fully succeeded.
    // Motorun kaldırılması tam başarılı olduktan sonra işaretli araçlar kaldırılır.
    const doUninstall = async (service: ManagedService, also: string[] = []) => {
        if (stateUnverified) {
            showToast('error', t('services.stateUnverifiedHint'));
            return;
        }
        // Capture whether the operator clicked the post-error Retry action before
        // clearing that error. The busy label must describe this request for its
        // entire lifetime, including the verified-cache reload below.
        const nextCleanupAttempt = retryCleanup
            ? (uninstallError ? 'retry' : 'initial')
            : null;
        setCleanupAttempt(nextCleanupAttempt);
        setBusy(service.id);
        setUninstallError(null);
        try {
            // alpha.123 (D-045): what goes together is removed on the server in
            // one durable operation; the window only follows it. The removal
            // route requires the request identity header, and a body that names
            // its request_id gets no header from the fetch interceptor, so the
            // same identity goes in both (alpha.123 lab: 428 without it).
            const removalID = also.length > 0 ? newRemovalRequestID() : '';
            const res = await fetch('/api/v1/service/uninstall', {
                method: 'POST',
                headers: removalID
                    ? { 'Content-Type': 'application/json', [REQUEST_ID_HEADER]: removalID }
                    : { 'Content-Type': 'application/json' },
                body: removalID
                    ? JSON.stringify({ service_id: service.id, remove_together: also, request_id: removalID })
                    : JSON.stringify({ service_id: service.id }),
            });
            if (res.status === 202) {
                const nameOfID = (id: string) => componentName(services.find((item) => item.id === id) ?? { id, name: id }, t);
                const done = await followRemovalOperation(await res.json(), (op) => setRemovalProgress(removalPhaseText(t, op.phase, nameOfID)));
                setRemovalProgress('');
                if (done?.status !== 'succeeded') {
                    const removed = (done?.removed ?? []).map(nameOfID).join(', ');
                    setUninstallError({ message: (done?.error?.message ?? t('services.actionFailed')) + (removed ? ' ' + t('rmrule.removedSoFar', { names: removed }) : '') });
                    if (!(await loadServices())) markStateUnverified();
                    announceComponentsChanged();
                    return;
                }
                closeUninstallDialog();
                showToast('success', t('rmrule.done', { names: done.removed.map(nameOfID).join(', ') }));
                if (!(await loadServices())) markStateUnverified();
                announceComponentsChanged();
                return;
            }
            if (!res.ok) {
                const error = await readApiError(res);
                if (error.code === 'SERVICE_STATE_REFRESH_FAILED') {
                    closeUninstallDialog();
                    handleStateRefreshFailure(error);
                    return;
                }
                // Package removal has already succeeded, but the idempotent webmail
                // cleanup still needs another attempt. Keep this stale target only as
                // the retry handle while the verified cache updates the service row.
                if (error.code === 'WEBMAIL_UNINSTALL_PARTIAL') {
                    // An ordinary uninstall can enter cleanup mode here. It is still
                    // the initial cleanup attempt, never a user-requested retry.
                    if (nextCleanupAttempt === null) setCleanupAttempt('initial');
                    const verified = await loadServices({ markUnverifiedOnFailure: false });
                    if (!verified) {
                        // Closing also resets the stale retry error/label. Do this
                        // before the fail-closed Rescan lock disables the fieldset,
                        // otherwise the operator can be trapped in this modal.
                        closeUninstallDialog();
                        markStateUnverified();
                        return;
                    }
                    // The partial-success copy directs the operator back to this
                    // dialog, so expose it only after a verified reload proves the
                    // dialog can safely stay open and its Retry action is reachable.
                    announceComponentsChanged();
                    setUninstallError(error);
                    setRetryCleanup(true);
                    showToast('error', apiErrorText(error, t, 'services.actionFailed'));
                    return;
                }
                // The removal and fresh scan succeeded; reload that verified cache while
                // keeping the firewall warning visible instead of retaining the old row.
                // Kaldırma ve taze tarama başarılıdır; eski satırı tutmak yerine güvenlik
                // duvarı uyarısını gösterirken doğrulanmış cache'i yeniden yükle.
                if (
                    error.code === 'FIREWALL_SYNC_FAILED' ||
                    error.code === 'MAIL_FILTER_SYNC_FAILED' ||
                    error.code === 'SERVICE_UNINSTALL_PARTIAL'
                ) {
                    closeUninstallDialog();
                    showToast('error', apiErrorText(error, t, 'services.actionFailed'));
                    if (!(await loadServices())) markStateUnverified();
                    announceComponentsChanged();
                    return;
                }
                setUninstallError(error);
                return;
            }
            closeUninstallDialog();
            // alpha.130 lab: the owner's own files next to a purged package
            // that were kept are named.
            const answer = (await answerBody(res)) as { owner_files_kept?: unknown; owner_files_copied?: unknown; owner_files_copy_dir?: unknown } | null;
            const ownerKept = Array.isArray(answer?.owner_files_kept) ? answer.owner_files_kept.filter((item): item is string => typeof item === 'string') : [];
            // Files that may be the owner's in the folders the purge emptied
            // are not put back; a copy is kept and its folder named.
            const ownerCopied = Array.isArray(answer?.owner_files_copied) ? answer.owner_files_copied.filter((item): item is string => typeof item === 'string') : [];
            const copyDir = typeof answer?.owner_files_copy_dir === 'string' ? answer.owner_files_copy_dir : '';
            showToast(
                'success',
                nextCleanupAttempt !== null
                    ? t('services.webmailCleanupCompleted')
                    : ownerCopied.length > 0 && copyDir
                        ? t('services.uninstalledOwnerCopied', { name: componentName(service, t), n: ownerCopied.length, dir: copyDir, files: ownerKept.join(', ') || '—' })
                    : service.installed_evidence === 'carried'
                        ? (ownerKept.length > 0
                            ? t('services.carried.turnedOffKept', { name: componentName(service, t), files: ownerKept.join(', ') })
                            : t('services.carried.turnedOff', { name: componentName(service, t) }))
                    : ownerKept.length > 0
                        ? t('services.uninstalledOwnerKept', { name: componentName(service, t), files: ownerKept.join(', ') })
                        : t('services.uninstalled', { name: componentName(service, t) }),
            );
            if (!(await loadServices())) markStateUnverified();
            announceComponentsChanged();
        } catch {
            // A transport/read exception can happen after the server has already
            // removed Roundcube. Reset the stale retry handle before the
            // fail-closed lock disables this fieldset, otherwise the dialog's
            // Cancel and Retry controls become unreachable.
            closeUninstallDialog();
            markStateUnverified();
            showToast('error', t('services.actionFailed'));
        } finally {
            setBusy(null);
            setCleanupAttempt(null);
            setRemovalProgress('');
        }
    };

    // Inline actions are for `service` rows, whose one unit shares the
    // catalogue id. Per-version units (php8.3-fpm) go through
    // handleInstanceAction below — the "default"-sentinel unit guessing that
    // used to live here is gone with B3b.
    // Satır içi eylemler `service` satırları içindir; onların tek unit'i
    // katalog id'siyle aynıdır. Sürüm başına unit'ler (php8.3-fpm) aşağıdaki
    // handleInstanceAction'dan geçer — eskiden burada yaşayan "default"
    // sentinel'li unit tahmini B3b ile gitti.
    const handleAction = async (service: ManagedService, action: 'start' | 'stop' | 'restart') => {
        if (stateUnverified) {
            showToast('error', t('services.stateUnverifiedHint'));
            return;
        }
        setActionOutcome(null);
        setBusy(service.id);
        try {
            // Target the unit the SCAN found, not the catalogue id. They differ
            // exactly where this broke live: BIND's id is "bind" but its unit is
            // "named", so every stop/restart called a unit that does not exist
            // and the row just sat there (operator, 24 Jul).
            // Hedef, taramanın bulduğu unit'tir; katalog id'si değil. İkisi tam
            // da bunun canlıda kırıldığı yerde ayrışır: BIND'in id'si "bind",
            // unit'i "named"; bu yüzden her durdur/yeniden başlat var olmayan bir
            // unit'i çağırıyor ve satır olduğu yerde kalıyordu (operatör, 24 Tem).
            const res = await fetch('/api/v1/service/action', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name: service.unit || service.id, action }),
            });
            if (!res.ok) {
                // Say WHY. A generic "action failed" toast is why a real error
                // read as "nothing happened".
                // NEDENİNİ söyle. Genel "işlem başarısız" balonu, gerçek bir
                // hatanın "hiçbir şey olmadı" diye okunmasının sebebiydi.
                const error = await readApiError(res);
                if (error.code === 'SERVICE_STATE_REFRESH_FAILED') {
                    handleStateRefreshFailure(error);
                    return;
                }
                if (isServiceActionOutcome(error)) {
                    // The action may have changed the service, so the list is
                    // read again under the outcome.
                    // İşlem hizmeti değiştirmiş olabilir; liste sonucun
                    // altında yeniden okunur.
                    setActionOutcome(error);
                    if (!(await loadServices())) markStateUnverified();
                    announceComponentsChanged();
                    return;
                }
                showToast('error', apiErrorText(error, t, 'services.actionFailed'));
                return;
            }
            // A success can leave something to know (a Stop that left the
            // unit marked as failed): it is said under the same notice.
            // Başarı, bilinmesi gereken bir şey bırakabilir.
            // An answer that cannot be read ends in the handler below: the
            // state is not verified, and nothing is assumed about it.
            const note = readServiceActionNote(await res.json());
            if (note) setActionOutcome(note);
            if (!(await loadServices())) markStateUnverified();
            announceComponentsChanged();
        } catch {
            // No answer arrived: the action may have been carried out. That is
            // not a failure; the notice above the list says the state is not
            // verified and offers the rescan.
            // Yanıt gelmedi: işlem yapılmış olabilir. Bu bir hata değildir;
            // listenin üstündeki bildirim durumun doğrulanmadığını söyler.
            markStateUnverified();
            showToast('warning', t('services.stateUnverifiedHint'));
        } finally {
            setBusy(null);
        }
    };

    // Start/stop ONE version of a runtime by its own unit. The endpoint
    // rescans server-side, so the follow-up load returns fresh per-instance
    // status.
    // Bir runtime'ın TEK sürümünü kendi unit'iyle başlat/durdur. Uç nokta
    // sunucu tarafında yeniden tarar; ardından gelen yükleme kopya-başına
    // taze durumu getirir.
    const handleInstanceAction = async (serviceId: string, unit: string, action: 'start' | 'stop' | 'restart') => {
        if (stateUnverified) {
            showToast('error', t('services.stateUnverifiedHint'));
            return;
        }
        setActionOutcome(null);
        setBusy(`${serviceId}:${unit}`);
        try {
            const res = await fetch('/api/v1/service/action', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name: unit, action }),
            });
            if (!res.ok) {
                const error = await readApiError(res);
                if (error.code === 'SERVICE_STATE_REFRESH_FAILED') {
                    handleStateRefreshFailure(error);
                    return;
                }
                if (isServiceActionOutcome(error)) {
                    // The action may have changed the service, so the list is
                    // read again under the outcome.
                    // İşlem hizmeti değiştirmiş olabilir; liste sonucun
                    // altında yeniden okunur.
                    setActionOutcome(error);
                    if (!(await loadServices())) markStateUnverified();
                    announceComponentsChanged();
                    return;
                }
                showToast('error', apiErrorText(error, t, 'services.actionFailed'));
                return;
            }
            // A success can leave something to know (a Stop that left the
            // unit marked as failed): it is said under the same notice.
            // Başarı, bilinmesi gereken bir şey bırakabilir.
            // An answer that cannot be read ends in the handler below: the
            // state is not verified, and nothing is assumed about it.
            const note = readServiceActionNote(await res.json());
            if (note) setActionOutcome(note);
            if (!(await loadServices())) markStateUnverified();
            announceComponentsChanged();
        } catch {
            // No answer arrived: the action may have been carried out. That is
            // not a failure; the notice above the list says the state is not
            // verified and offers the rescan.
            // Yanıt gelmedi: işlem yapılmış olabilir. Bu bir hata değildir;
            // listenin üstündeki bildirim durumun doğrulanmadığını söyler.
            markStateUnverified();
            showToast('warning', t('services.stateUnverifiedHint'));
        } finally {
            setBusy(null);
        }
    };

    const isRunning = (s: ManagedService) => isServiceRunning(s.status);
    // Installed, with a unit of its own, and not running: the row's one red.
    // Kurulu, kendi unit'i var ve çalışmıyor: satırın tek kırmızısı.
    const rowStopped = (s: ManagedService) => s.is_installed === true && s.kind !== 'tool' && s.status !== 'installed' && !isRunning(s) && componentStateWord(s) !== 'waiting';

    // A requirement token is either a ROLE (seat name: any member satisfies
    // it — "smtp-server" after the operator's "maybe I'll install a different
    // SMTP server") or a component id. Roles localize, ids resolve to their
    // catalog display name; the raw token never reaches the screen.
    // Gereksinim belirteci ya bir ROLdür (koltuk adı: herhangi bir üye tatmin
    // eder — operatörün "belki başka bir SMTP sunucusu kurarım"ı sonrası
    // "smtp-server") ya da bileşen id'sidir. Roller yerelleşir, id'ler katalog
    // görünen adına çözülür; ham belirteç ekrana hiç çıkmaz.
    const reqLabel = (token: string) => {
        if (REQ_ROLE_KEYS[token]) return t(REQ_ROLE_KEYS[token] as Parameters<typeof t>[0]);
        return services.find((x) => x.id === token)?.name ?? token;
    };
    const reqNames = (tokens?: string[]) => (tokens ?? []).map(reqLabel).join(', ');
    // alpha.123: the component whose missing requirements are shown.
    const [needsTarget, setNeedsTarget] = useState<ManagedService | null>(null);
    // alpha.125: a check in the background keeps the list usable; only the
    // first check of a server with no stored list holds the controls, and the
    // check buttons wait for the check they would start again.
    // Arka plandaki kontrol listeyi kilitlemez.
    const pageControlsBusy = busy !== null || (scanning && scannedAt === null);
    const scanControlsBusy = scanning || busy !== null;
    const readinessMessage = hostMutationReadiness === null
        ? t('services.mutationReadiness.checking')
        : hostMutationReadiness.ready
            ? ''
            : t(
                `services.mutationReadiness.${hostMutationReadiness.reason ?? 'state_unverified'}` as Parameters<typeof t>[0],
            );
    const mutationControlsDisabled =
        pageControlsBusy
        || stateUnverified
        || hostMutationReadiness?.ready !== true;
    const openProfilePlan = (profile: ManagedMailProfile) => {
        if (stateUnverified || !profile.available) return;
        setProfileTarget(profile);
    };
    const installProfile = async (chosenHostname: string) => {
        const profile = profileTarget;
        if (!profile || stateUnverified || !profile.available) return;
        setProfileTarget(null);
        await startInstall({
            serviceId: profile.id,
            name: mailProfileName(profile, t),
            operationKind: 'mail_profile_install',
            ...(chosenHostname ? { mailHostname: chosenHostname } : {}),
        });
    };

    // Ready bundles (alpha.94, D-034). A mail bundle opens the mail install
    // dialogue of its profile, unchanged; a database or web bundle asks once
    // and then installs its missing components in order, one component
    // install at a time (alpha.101: it has no Verify; the page's Rescan reads
    // the components again).
    // Hazır paketler: posta paketi kendi profilinin penceresini açar; veritabanı
    // ve web paketi bir kez sorar ve eksik bileşenleri sırayla kurar.
    // Before every step the page's change gate is read again: an unverified
    // page state, or a host that is not ready for changes (read afresh, not
    // the last poll), stops the sequence with Continue.
    // Her adımdan önce sayfanın değişiklik kapısı yeniden okunur.
    // The gate runs inside the effect of the step that just ended, with the
    // closure of an earlier render: it reads the flag through the ref, which
    // is set synchronously, and again after the readiness read.
    // Kapı bayrağı ref üzerinden okur; ref eşzamanlı kurulur.
    const bundleGate = async (): Promise<string | null> => {
        if (stateUnverifiedRef.current) return t('services.stateUnverifiedHint');
        if (!(await loadHostMutationReadiness())) return t('services.bundles.gatedReadiness');
        if (stateUnverifiedRef.current) return t('services.stateUnverifiedHint');
        return null;
    };
    const installedNow = () => new Set(services.filter((service) => service.is_installed === true).map((service) => service.id));
    const bundleSequence = useBundleSequence(componentOperation, installedNow, (bundleId, componentId, index, total) => {
        const bundle = bundles.find((candidate) => candidate.id === bundleId);
        const component = componentName(services.find((service) => service.id === componentId) ?? componentId, t);
        const nameOf = (id: string) => componentName(services.find((service) => service.id === id) ?? id, t);
        return t('services.bundles.operationLabel', {
            component,
            bundle: bundle ? bundleName(bundle, t, nameOf) : component,
            n: index + 1,
            total,
        });
    }, bundleGate);
    // A mail bundle cannot start before the server's DNS identity is ready;
    // the Panel blocks it too, and the page does not offer it (D-021).
    // Repair opens the dialogue in its repair form whatever the profile's
    // state: it completes what is missing and proves the setup.
    // Posta paketi DNS kimliği hazır olmadan başlayamaz; Onar diyaloğu onarım
    // biçiminde açar.
    const openMailBundle = (bundle: ReadyBundle) => {
        if (!dnsIdentityReady) return;
        const profile = profiles.find((candidate) => candidate.id === bundle.profile_id);
        if (!profile) return;
        setProfileRepair(bundle.action === 'repair');
        setProfileFreshInstall(bundle.action !== 'repair' && bundleChipState(bundle, bundles) === 'available');
        openProfilePlan(profile);
    };
    const openComponentBundle = (bundle: ReadyBundle) => {
        if (mutationControlsDisabled) {
            showToast('warning', stateUnverified ? t('services.stateUnverifiedHint') : readinessMessage);
            return;
        }
        setBundleTarget(bundle);
    };
    const confirmComponentBundle = (choices: BundleChoices) => {
        const bundle = bundleTarget;
        setBundleTarget(null);
        if (!bundle || mutationControlsDisabled) return;
        bundleSequence.begin(bundle, choices);
    };
    // The mail strip's one-line notices, in place of the boxes that stood
    // above the mail stack cards: why mail cannot be installed yet, who acts
    // and where (owner decision, 2026-10-17).
    // Posta şeridinin tek satırlık notları: posta neden henüz kurulamaz, kim
    // ve nerede işlem yapar.
    const mailSecondary = !dnsIdentityReady && mailDNSGuidance !== null;
    // The notice's action opens the same in-place mail dialog when setup has
    // finished (its access step asks the main DNS server for the record);
    // before that, setup itself, with a banner that says why (alpha.114).
    // Bildirimin eylemi ayni yerinde posta penceresini acar.
    const openMailFromNotice = () => {
        const profile = profiles.find((candidate) => candidate.id === 'protected-mail' && candidate.available) ?? profiles.find((candidate) => candidate.available);
        if (mailThroughSetup && profile && !stateUnverified) setProfileTarget(profile);
        else navigate('/setup?purpose=mail');
    };
    const setupReady = setupSnapshot?.status === 'ready' || setupSnapshot?.extension === true;
    const mailNotice = mailSecondary && mailDNSGuidance ? (
        <div role='status' className='min-w-0 basis-full text-sm text-fg' data-mail-dns-secondary=''>
            <p className='flex flex-wrap items-baseline gap-x-2 gap-y-1'>
                <span>{t('services.mailProfiles.secondary.short')}</span>
                <span className='inline-flex flex-wrap gap-x-2 break-all rounded-md border border-border bg-surface px-2 py-0.5 text-xs' data-mail-dns-record=''>
                    <span className={mailDNSGuidance.recordName ? 'font-mono' : 'text-fg-muted'}>{mailDNSGuidance.recordName || t('services.mailProfiles.secondary.nameUnknown')}</span>
                    <span className='font-mono'>A</span>
                    <span className={mailDNSGuidance.recordValue ? 'font-mono' : 'text-fg-muted'}>{mailDNSGuidance.recordValue || t('services.mailProfiles.secondary.valueUnknown')}</span>
                </span>
                <span className='text-fg-subtle' aria-hidden='true'>·</span>
                <button type='button' onClick={openMailFromNotice} className='font-semibold text-primary underline decoration-1 underline-offset-[3px] hover:decoration-2 max-sm:min-h-11'>
                    {t(setupReady ? 'services.mailProfiles.secondary.extend' : 'services.mailProfiles.secondary.openSetup')}
                </button>
            </p>
            <details className='mt-1 text-xs text-fg-muted'>
                <summary className='cursor-pointer font-medium text-fg-muted max-sm:min-h-11'>{t('services.bundles.mailWhy')}</summary>
                <p className='mt-1 max-w-[75ch] leading-5'>
                    {mailDNSGuidance.primaryNameserver
                        ? t('services.mailProfiles.secondary.body', { primary: mailDNSGuidance.primaryIP ? `${mailDNSGuidance.primaryNameserver} (${mailDNSGuidance.primaryIP})` : mailDNSGuidance.primaryNameserver })
                        : t('services.mailProfiles.secondary.bodyUnnamed')}
                </p>
                <p className='mt-1 max-w-[75ch] leading-5' data-mail-dns-channel={mailDNSGuidance.peerRecordChannel ? 'yes' : 'no'}>
                    {t(mailDNSGuidance.peerRecordChannel ? 'services.mailProfiles.secondary.channel' : 'services.mailProfiles.secondary.noChannel')}
                </p>
                <p className='mt-1 max-w-[75ch] leading-5'>{t('services.mailProfiles.secondary.next')}</p>
            </details>
        </div>
    ) : !dnsIdentityReady && bundles.some((bundle) => bundle.category === 'email' && bundle.status !== 'unknown') ? (
        <p role='status' className='flex min-w-0 basis-full flex-wrap items-baseline gap-x-2 text-sm text-fg' data-mail-dns-required=''>
            <span>{t('services.mailProfiles.dnsRequiredShort')}</span>
            <span className='text-fg-subtle max-sm:hidden' aria-hidden='true'>·</span>
            <button type='button' onClick={() => navigate('/dns-infrastructure')} className='font-semibold text-primary underline decoration-1 underline-offset-[3px] hover:decoration-2 max-sm:min-h-11'>
                {t('services.mailProfiles.configureDNS')}
            </button>
        </p>
    ) : undefined;

    const requestComponentAction = (action: PendingComponentAction) => {
        if (mutationControlsDisabled) {
            showToast('warning', stateUnverified ? t('services.stateUnverifiedHint') : readinessMessage);
            return;
        }
        setPendingAction(action);
    };

    // ?component=<id>&install=<package?> (alpha.118 for PHP-FPM, every
    // component since alpha.122): another screen's "Install X" opens this page
    // at X's row with X's own install dialog, whose review lists what comes
    // with it; nothing starts before the owner confirms. A PHP version
    // (install=php8.4-fpm) opens that version's install. A component that is
    // installed, blocked or not offered here opens nothing; its row, which
    // the search shows, says why. The link is used once and leaves the address.
    // Başka ekranın "X'i kur" bağlantısı bu sayfayı X'in satırında ve X'in kendi
    // kurulum penceresiyle açar; sahip onaylamadan hiçbir şey başlamaz.
    const installLinkRef = useRef(false);
    useEffect(() => {
        const params = new URLSearchParams(location.search);
        const pkg = params.get('install');
        if (installLinkRef.current || pkg === null || loading || hostMutationReadiness === null) return;
        installLinkRef.current = true;
        const target = services.find((service) => service.id === params.get('component'));
        const version = /^php([0-9]+\.[0-9]+)-fpm$/.exec(pkg)?.[1];
        if (target && target.id === 'php-fpm' && version) {
            requestComponentAction({ kind: 'install-package', service: target, pkg, version });
        } else if (target && pkg === '' && target.is_installed === true && target.kind === 'runtime' && !target.requires_missing?.length) {
            // alpha.140: an installed runtime still opens what the link asks
            // for. Installed by version (Node.js): its version list, where
            // another version is installed (an app may need 24 while 22 is
            // here). The distribution's own single copy (Python, no copy the
            // panel installed): its repair, which shows what it adds first
            // and installs a missing part of the component (the venv module)
            // after confirmation. Any other runtime keeps the notice.
            // Kurulu çalışma ortamında bağlantı sürüm listesini ya da onarımı açar.
            const distributionOwn = !isTarballRuntime(target) && (target.instances ?? []).every((copy) => !copy.managed);
            if (mutationControlsDisabled) showToast('warning', stateUnverified ? t('services.stateUnverifiedHint') : readinessMessage);
            else if (isTarballRuntime(target)) setOpenDrawers((prev) => new Set(prev).add(target.id));
            else if (distributionOwn && target.repair_available) requestComponentAction({ kind: 'repair', service: target });
            else showToast('info', t('services.installLinkInstalled', { name: componentName(target, t) }));
        } else if (target && pkg === '' && target.is_installed === false && !target.conflict_with && !target.not_offered && !(target.requires_missing?.length && isTarballRuntime(target))
            && !(target.category === 'email' && mailSetupParts.has(target.id)) && target.id !== 'pdns' && target.id !== 'bind') {
            if (mutationControlsDisabled) showToast('warning', stateUnverified ? t('services.stateUnverifiedHint') : readinessMessage);
            else if (isTarballRuntime(target)) setOpenDrawers((prev) => new Set(prev).add(target.id));
            else setInstallTarget(target);
        } else if (target && pkg === '') {
            showToast('info', t(target.is_installed === true ? 'services.installLinkInstalled' : 'services.installLinkBlocked', { name: componentName(target, t) }));
        } else {
            showToast('warning', t('services.installLinkUnavailable', { package: pkg }));
        }
        params.delete('install');
        const query = params.toString();
        navigate(location.pathname + (query ? `?${query}` : '') + location.hash, { replace: true });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [loading, location.search, services, hostMutationReadiness]);

    // ?bundle=<id> (alpha.127): another screen's "Install webmail" opens this
    // page at that ready setup with its own install dialog, the same one its
    // chip opens; nothing starts before the owner confirms there. A setup that
    // is installed or cannot start yet only opens its category, whose strip
    // says why. The link is used once and leaves the address.
    // Başka ekranın "Web postasını kur" bağlantısı hazır kurulumun kendi
    // penceresini açar; sahip onaylamadan hiçbir şey başlamaz.
    const bundleLinkRef = useRef(false);
    useEffect(() => {
        const params = new URLSearchParams(location.search);
        const id = params.get('bundle');
        if (bundleLinkRef.current || id === null || loading || hostMutationReadiness === null) return;
        bundleLinkRef.current = true;
        const bundle = bundles.find((candidate) => candidate.id === id);
        if (bundle) {
            setCollapsed((prev) => { const next = new Set(prev); next.delete(bundle.category); return next; });
            const state = bundleChipState(bundle, bundles);
            const startable = (state === 'available' || state === 'partial') && !mutationControlsDisabled && !componentOperation.locked
                && (bundle.action_route !== 'mail_profile' || dnsIdentityReady);
            if (startable) {
                if (bundle.action_route === 'mail_profile') openMailBundle(bundle);
                else openComponentBundle(bundle);
            } else {
                const nameOf = (component: string) => componentName(services.find((service) => service.id === component) ?? component, t);
                showToast('info', t(state === 'verified' || state === 'included' ? 'services.installLinkInstalled' : 'services.installLinkBlocked', { name: bundleName(bundle, t, nameOf) }));
                window.requestAnimationFrame?.(() => document.querySelector(`[data-bundle-strip="${bundle.category}"]`)?.scrollIntoView({ block: 'start' }));
            }
        }
        params.delete('bundle');
        const query = params.toString();
        navigate(location.pathname + (query ? `?${query}` : '') + location.hash, { replace: true });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [loading, location.search, bundles, hostMutationReadiness]);

    const confirmComponentAction = async (confirmed: string[] = []) => {
        const action = pendingAction;
        if (!action || hostMutationReadiness?.ready !== true || stateUnverified) return;
        setPendingAction(null);
        switch (action.kind) {
        case 'service':
            await handleAction(action.service, action.action);
            break;
        case 'instance':
            await handleInstanceAction(action.service.id, action.unit, action.action);
            break;
        case 'repair':
            await startInstall({
                serviceId: action.service.id,
                name: componentName(action.service, t),
                ...(action.service.repair_package ? { package: action.service.repair_package } : {}),
                // alpha.108 (owner finding): what a repair install brings is
                // shown and confirmed like any other install.
                ...(action.service.id !== 'roundcube' ? { checkInstalls: true, confirmInstalls: confirmed } : {}),
            });
            break;
        case 'install-package':
            await startInstall({
                serviceId: action.service.id,
                package: action.pkg,
                name: `${componentName(action.service, t)} ${action.version}`,
                // alpha.108 (owner finding: "PHP-FPM 8.6 kurulsun mu?" showed
                // no preview, then was refused): the version list's install
                // carries what the owner confirmed in its dialog.
                checkInstalls: true,
                confirmInstalls: confirmed,
            });
            break;
        case 'install-node':
            await startInstall({
                serviceId: action.service.id,
                version: action.version,
                name: `Node ${action.version}`,
            });
            break;
        }
        void loadHostMutationReadiness();
    };

    return (
        <div className="p-6 md:p-8">
            <PageHeader
                title={t('nav.services')}
                subtitle={t('services.subtitle')}
                breadcrumb={[t('common.home'), t('nav.services')]}
            />

            <FirewallBar
                place="components"
                readiness={hostMutationReadiness}
                readinessMessage={readinessMessage}
                onRefreshReadiness={loadHostMutationReadiness}
                refreshKey={scanRound}
            />

            {hostMutationReadiness?.ready === false && !ownOperation && !afterOwn && (
                <section role='status' className='mb-4 rounded-xl border border-warning-mark/60 bg-warning-mark/20 px-4 py-3 text-sm text-fg'>
                    <span className='font-semibold'>{t('services.mutationReadiness.title')}</span>{' '}
                    {readinessMessage}{' '}
                    {/* The readiness poll above lifts this by itself (owner rule 2026-10-14). */}
                    {t('services.mutationReadiness.autoResume')}
                </section>
            )}

            <div className="mb-4 flex flex-wrap items-center gap-3">
                <button
                    onClick={scan}
                    disabled={scanControlsBusy}
                    className="inline-flex items-center gap-2 rounded-lg border border-border-strong bg-surface px-3 py-1.5 text-sm font-medium text-fg transition-colors hover:bg-surface-2 disabled:opacity-50 max-sm:min-h-11"
                >
                    <RefreshCw className={`h-4 w-4 ${scanning ? 'animate-spin' : ''}`} />
                    {scanning ? t('services.scanning') : scannedAt ? t('services.rescan') : t('services.scanNow')}
                </button>
                {/* Two different sentences the operator must be able to
                    tell apart: "I am looking at this server now" and "I am
                    showing you what was last seen". While a check runs, the
                    page says the first — and, when a cached snapshot is still
                    on screen underneath, it says the second in the same
                    breath, so the rows below are never mistaken for what the
                    running check is about to find.
                    Operatörün ayırt edebilmesi gereken iki ayrı cümle: "şu an
                    bu sunucuya bakıyorum" ve "sana en son görüleni
                    gösteriyorum". Kontrol koşarken sayfa birincisini söyler ve
                    altta hâlâ önbellek görüntüsü duruyorsa ikincisini de aynı
                    nefeste söyler; böylece aşağıdaki satırlar, koşan kontrolün
                    birazdan bulacağı şeyle karıştırılmaz. */}
                <span role="status" aria-live="polite" className="flex flex-wrap items-center gap-x-2 text-xs text-fg-subtle">
                    {scanning ? (
                        <>
                            <span className="font-medium text-fg-muted">{t('services.checkingNow')}</span>
                            {scannedAt && <span>{t('services.showingLastSeen')}</span>}
                        </>
                    ) : scannedAt ? (
                        t('services.lastScan', { time: formatDateTime(new Date(scannedAt), locale) })
                    ) : (
                        t('services.neverScannedShort')
                    )}
                </span>
                {scannedAt && services.length > 0 && (
                    // justify-end on a row that cannot fit pushes the overflow
                    // off the LEFT edge, where nothing can reach it: at 390px
                    // the two view buttons were clipped by the viewport rather
                    // than wrapped (register R-047). The row is end-aligned only
                    // once there is room to end-align it; below that it starts
                    // at the left margin like everything else on the page, and
                    // the view cluster wraps instead of overflowing.
                    // justify-end, sığmayan bir satırda taşmayı SOL kenardan
                    // dışarı iter; orada ona kimse ulaşamaz: 390px'te iki
                    // görünüm düğmesi sarılmak yerine görünür alan tarafından
                    // kırpılıyordu (defter R-047). Satır ancak sağa yaslanacak
                    // yer varken sağa yaslanır; altında, sayfadaki her şey gibi
                    // sol kenardan başlar ve görünüm kümesi taşmak yerine alt
                    // satıra iner.
                    <div className="ml-auto flex w-full flex-wrap items-center justify-start gap-x-5 gap-y-2 sm:w-auto sm:justify-end">
                        <div className="w-full sm:w-56">
                            <SearchInput value={query} onChange={setQuery} placeholder={t('services.search')} />
                        </div>
                        {/* Fold controls, clearly separated from the search by
                            the larger gap-x-5. No view switch since alpha.122:
                            the list is every component, installed ones first. */}
                        <div className="flex gap-1 text-xs" data-fold-controls="">
                            <button onClick={expandAll} className="whitespace-nowrap rounded-md px-2 py-1 max-sm:min-h-11 text-fg-muted hover:bg-surface-2 hover:text-fg">
                                {t('services.expandAll')}
                            </button>
                            <button onClick={collapseAll} className="whitespace-nowrap rounded-md px-2 py-1 max-sm:min-h-11 text-fg-muted hover:bg-surface-2 hover:text-fg">
                                {t('services.collapseAll')}
                            </button>
                        </div>
                    </div>
                )}
            </div>

            <ServiceActionNotice outcome={actionOutcome} onClose={() => setActionOutcome(null)} className="mb-4" />

            {/* Two different situations, two sentences (D-024): an action was
                sent and its result is unknown, or nothing was sent and the
                state could not be read (set14b O2: with the Agent stopped the
                page said an action "may have completed" when none had run).
                İki ayrı durum, iki cümle: işlem gönderildi ve sonucu bilinmiyor,
                ya da hiçbir şey gönderilmedi ve durum okunamadı. */}
            {stateUnverified && verification.cause.kind === 'action' && (
                <div role="alert" className="mb-4 flex items-start gap-3 rounded-xl border border-warning-mark/60 bg-warning-mark/10 p-4">
                    <ShieldOff className="mt-0.5 h-5 w-5 shrink-0 text-warning" />
                    <div>
                        <div className="text-sm font-semibold text-fg">{t('services.stateUnverifiedTitle')}</div>
                        <p className="text-sm text-fg-muted">{t('services.stateUnverifiedHint')}</p>
                    </div>
                </div>
            )}
            {stateUnverified && verification.cause.kind === 'read' && (
                <div role="alert" className="mb-4 flex flex-wrap items-start gap-3 rounded-xl border border-warning-mark/60 bg-warning-mark/10 p-4">
                    <ShieldOff className="mt-0.5 h-5 w-5 shrink-0 text-warning" />
                    <div className="min-w-0 grow basis-56">
                        <div className="text-balance text-sm font-semibold text-fg">{t('services.stateUnreadTitle')}</div>
                        <p className="mt-0.5 max-w-[75ch] text-sm text-fg-muted">{t('services.stateUnreadHint', {
                            reason: verification.cause.error ? apiErrorText(verification.cause.error, t, 'services.scanFailed') : t('services.scanFailed'),
                        })}</p>
                    </div>
                    <div className="ml-auto shrink-0">
                        <Button variant="secondary" icon={RefreshCw} onClick={scan} disabled={scanControlsBusy}>
                            {scanning ? t('services.scanning') : t('services.rescan')}
                        </Button>
                    </div>
                </div>
            )}

            {/* The honest first state of a server nobody has scanned: the
                catalogue below is real, its installed/absent column is not
                known yet, and the one thing that resolves that is one click
                away. Neutral, not warning-coloured — semantic colour is
                reserved for something actually being wrong, and a host that
                has simply not been looked at yet is the normal beginning.
                Hiç taranmamış bir sunucunun dürüst ilk durumu: aşağıdaki
                katalog gerçektir, kurulu/yok sütunu ise henüz bilinmiyor ve
                bunu çözecek tek şey bir tık ötede. Nötr, uyarı renginde değil
                — anlam taşıyan renk gerçekten bozuk olan için ayrılmıştır. */}
            {!loading && hostNeverChecked && (
                <section role="status" className="mb-4 flex flex-wrap items-start gap-3 rounded-xl border border-border bg-surface p-4">
                    <ScanSearch className="mt-0.5 h-5 w-5 shrink-0 text-fg-muted" />
                    {/* The same rule as the setup journey's rows: `flex-1`
                        alone bases this block at zero width, so at 390px the
                        button kept the row on one line and squeezed the text
                        to 122px - three lines of a title that fits on one. A
                        real basis wraps the button onto its own line instead.
                        Kurulum yolculuğu satırlarıyla aynı kural: tek başına
                        `flex-1` bu bloğu sıfır genişlikte tabanlar; 390px'te
                        düğme satırı tek satırda tutup metni 122px'e sıkıştırdı
                        - bir satıra sığan başlık üç satır oldu. */}
                    <div className="min-w-0 grow basis-56">
                        {/* text-balance: at 390px this title left "yet" alone
                            on its own line. Balanced wrapping splits it evenly
                            instead of stranding the last word.
                            text-balance: 390px'te bu başlık son sözcüğü tek
                            başına alt satıra bırakıyordu. */}
                        <div className="text-balance text-sm font-semibold text-fg">{t('services.notCheckedTitle')}</div>
                        <p className="mt-0.5 text-sm text-fg-muted">{t('services.notCheckedHint')}</p>
                        {/* The fallback state, named. Reaching "not checked
                            yet" because the automatic check FAILED is not the
                            same as reaching it because no check has run, and
                            only one of the two is fixed by pressing the button
                            again. This is a real failure, so it may carry the
                            warning colour the calm card around it may not.
                            Geri düşülen durum, adıyla. "Henüz bakılmadı"ya
                            otomatik kontrol BAŞARISIZ olduğu için gelmek, hiç
                            kontrol koşmadığı için gelmekle aynı şey değildir.
                            Bu gerçek bir hatadır; çevresindeki sakin kartın
                            taşıyamayacağı uyarı rengini taşıyabilir. */}
                        {autoCheckFailed && (
                            <p className="mt-1.5 text-sm font-medium text-warning">{t('services.autoCheckFailed')}</p>
                        )}
                    </div>
                    <div className="ml-auto shrink-0">
                        <Button variant="primary" icon={ScanSearch} onClick={scan} disabled={scanControlsBusy}>
                            {scanning ? t('services.scanning') : t('services.scanNow')}
                        </Button>
                    </div>
                </section>
            )}


            {loading ? (
                <div className="flex flex-col items-center justify-center gap-3 py-16 text-sm text-fg-muted">
                    <Spinner />
                    {scanning && <span>{t('services.autoScanning')}</span>}
                </div>
            ) : !scannedAt && services.length === 0 ? (
                <EmptyState
                    icon={ScanSearch}
                    title={t('services.neverScanned')}
                    hint={t('services.neverScannedHint')}
                />
            ) : (
                <>
                {/* alpha.122: the whole list, with how many are installed;
                    a search says how many of them it shows.
                    Bütün liste ve kurulu sayısı; arama kaçını gösterdiğini söyler. */}
                <p className="mb-2 text-xs text-fg-subtle" data-component-count="">
                    {q === ''
                        ? t('services.countInstalled', { total: listed.length, installed: listed.filter((s) => s.is_installed === true).length })
                        : t('services.matchCount', { shown: filtered.length, total: listed.length })}
                </p>
                {/* A fresh server: nothing installed yet is a starting point,
                    said once above the list it starts from.
                    Taze sunucu: hiçbir şeyin kurulu olmaması bir başlangıçtır. */}
                {q === '' && !hostNeverChecked && services.length > 0 && !services.some((s) => s.is_installed === true) && (
                    <p className="mb-4 text-sm text-fg-muted" data-none-installed="">{t('services.noneInstalledYet')}</p>
                )}
                {filtered.length === 0 && q !== '' && (
                    <div className="mb-4 rounded-xl border border-border bg-surface p-8 text-center text-sm text-fg-muted">
                        {t('services.noMatches')}
                    </div>
                )}
                {/* The list is drawn when a row matches, or, with nothing
                    searched, when there are ready bundles to offer.
                    Liste, eşleşen satır varken ya da arama yokken paket varken çizilir. */}
                {(filtered.length > 0 || (q === '' && bundles.length > 0)) && (
                <div id='bundles' tabIndex={-1} className="space-y-4 scroll-mt-24 outline-none">
                    {/* A component whose category is not in categoryOrder used to
                        render NOWHERE: the map only walks known categories and
                        there was no leftover bucket — so a newly added component
                        installed fine and was invisible on this page, while still
                        counting in the "Catalog (n)" button. Adding the unknown
                        categories to the walk means a new component always shows
                        up somewhere, which is the whole promise of this page.
                        Kategorisi categoryOrder'da olmayan bir bileşen HİÇBİR
                        YERDE çizilmiyordu: map yalnız bilinen kategorileri
                        dolaşıyor ve artık kova yoktu — yani yeni eklenen bileşen
                        sorunsuz kuruluyor ama bu sayfada görünmüyordu, üstelik
                        "Katalog (n)" sayacında görünmeye devam ediyordu.
                        Bilinmeyen kategorileri de dolaşıma katmak, yeni bir
                        bileşenin her zaman bir yerde görünmesi demektir; bu
                        sayfanın bütün vaadi de budur. */}
                    {[...categoryOrder, ...unknownCategories(filtered)].map(({ id: cat, labelKey, icon: CatIcon, tint }) => {
                        const group = filtered.filter((s) => s.category === cat);
                        // A category with ready bundles shows its strip
                        // while nothing is searched (alpha.94).
                        // Paketi olan bölüm, arama yokken şeridini gösterir.
                        const hasBundles = q === '' && bundles.some((bundle) => bundle.category === cat);
                        if (group.length === 0 && !hasBundles) return null;
                        const counted = group.length > 0 ? group : listed.filter((s) => s.category === cat);
                        const installedCount = counted.filter((s) => s.is_installed).length;
                        // "0/6" would be a count of a census nobody took.
                        // A group nothing is known about shows a dash.
                        // "0/6", kimsenin yapmadığı bir sayımın sonucu olurdu.
                        const groupChecked = counted.some((s) => !notChecked(s));
                        const isOpen = q !== '' || !collapsed.has(cat);
                        return (
                            <section key={cat} className="overflow-hidden rounded-xl border border-border-strong bg-surface">
                                <button
                                    type="button"
                                    onClick={() => toggleGroup(cat)}
                                    className="flex w-full items-center gap-3 px-4 py-3.5 text-left transition-colors hover:bg-surface-2/60"
                                >
                                    <span className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg ${tint}`}>
                                        <CatIcon className="h-5 w-5" />
                                    </span>
                                    <span className="text-lg font-semibold text-fg">{t(labelKey as Parameters<typeof t>[0])}</span>
                                    <span className="text-sm text-fg-subtle tabular-nums">
                                        {groupChecked ? `${installedCount}/${counted.length}` : '—'}
                                    </span>
                                    <span className="ml-auto text-fg-subtle">
                                        {isOpen ? <ChevronDown className="h-4 w-4" /> : <ChevronRight className="h-4 w-4" />}
                                    </span>
                                </button>
                                {isOpen && hasBundles && (
                                    <ReadyBundleStrip
                                        category={cat}
                                        bundles={bundles}
                                        services={services}
                                        profiles={profiles}
                                        run={bundleSequence.run}
                                        disabled={mutationControlsDisabled || componentOperation.locked || (cat === 'email' && !dnsIdentityReady)}
                                        scanning={scanning}
                                        notice={cat === 'email' ? mailNotice : undefined}
                                        onMail={openMailBundle}
                                        onComponents={openComponentBundle}
                                    />
                                )}
                                {isOpen && group.length > 0 && (
                                    <ul className="border-t border-border">
                                        {group.map((s) => {
                                            const running = isRunning(s);
                                            return (
                                                <li key={s.id} className={`relative flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-border px-4 py-3.5 last:border-0 hover:bg-surface-2/40 xl:grid ${versionColumn ? 'xl:grid-cols-[minmax(0,1fr)_7.5rem_8rem_17rem]' : 'xl:grid-cols-[minmax(0,1fr)_8rem_17rem]'}`} data-component-row="">
                                                    {/* Selective dimming, not block opacity: the name stays
                                                        readable in the light theme; state is carried by the
                                                        muted tone + status text + Install button.
                                                        / Blok saydamlık değil seçici soldurma: ad açık temada
                                                        da okunur kalır; durumu soluk ton + durum yazısı +
                                                        Kur düğmesi anlatır. */}
                                                    <div className="flex min-w-[min(100%,15rem)] flex-1 basis-60 items-center gap-3 xl:min-w-0">
                                                        {/* One line icon per component, from one map (alpha.94);
                                                            the Panel's emoji is not drawn. A row that is not
                                                            installed keeps the muted tint.
                                                            Bileşen başına tek çizgi ikon, tek eşlemden. */}
                                                        <RowIcon id={s.id} category={s.category} installed={s.is_installed === true} />
                                                        <div className="min-w-0">
                                                            {/* Every row is a door to its own page. Manage used
                                                                to be the only one, and it is drawn for an
                                                                INSTALLED non-tool alone — so on a fresh host,
                                                                where nothing is installed and nothing has been
                                                                checked, the page that explains each component's
                                                                state was reachable only by typing its URL.
                                                                The row itself is now a real link: it opens with
                                                                a click, with the keyboard, and in a new tab on
                                                                middle-click, and its accessible name is the
                                                                component's. Manage stays the primary action
                                                                where it exists — this is the row, not a second
                                                                button competing with it.
                                                                Her satır kendi sayfasının kapısıdır. Eskiden tek
                                                                kapı Yönet'ti ve o yalnız KURULU, tool olmayan
                                                                bileşene çizilir — yani hiçbir şeyin kurulu
                                                                olmadığı, hiçbir şeye bakılmadığı taze makinede,
                                                                her bileşenin durumunu anlatan sayfaya ancak
                                                                adresi elle yazarak ulaşılabiliyordu. Artık
                                                                satırın kendisi gerçek bir bağlantıdır: tıkla,
                                                                klavyeyle ve orta tıkla yeni sekmede açılır;
                                                                erişilebilir adı bileşenin adıdır. Yönet, var
                                                                olduğu yerde birincil eylem olarak kalır. */}
                                                            <Link
                                                                to={`/components/${s.id}`}
                                                                className={`rounded-md text-base font-medium outline-none after:absolute after:inset-0 after:content-[''] focus-visible:ring-2 focus-visible:ring-primary/40 ${s.is_installed ? 'text-fg' : 'text-fg-muted'}`}
                                                            >
                                                                <KeepWords text={componentName(s, t)} />
                                                            </Link>
                                                            <div className="text-pretty text-xs text-fg-subtle">{componentDescription(s, t)}</div>
                                                            {s.dbmanager && <Suspense fallback={null}><DBManagerEntryLines entry={s.dbmanager} /></Suspense>}
                                                            {/* alpha.120: only while an emergency is open; relative: above the row link. */}
                                                            {emergencyRows.has(s.id) && (
                                                                <Link to={emergencyPath(s.id)} className="relative mt-1 inline-block rounded bg-danger/10 px-2 py-0.5 text-xs font-semibold text-danger underline-offset-2 hover:underline" data-row-emergency={s.id}>
                                                                    {t('emg.rowBadge')}
                                                                </Link>
                                                            )}
                                                            {/* alpha.118: an installed tool whose own component is
                                                                gone (owner's Boston screens: phpPgAdmin stayed after
                                                                PostgreSQL). Read from the scan; the two actions only
                                                                open their ordinary dialogs. relative: above the row link.
                                                                Kurulu aracın bileşeni gitmiş; iki eylem olağan pencereleri açar. */}
                                                            {s.is_installed === true && s.needs_missing?.length ? (
                                                                <div className="relative mt-1 flex flex-wrap gap-x-3 text-pretty text-xs text-warning" data-tool-needs={s.needs_missing.join(' ')}>
                                                                    <span>{t(s.kind === 'tool' ? 'services.toolNeeds' : 'rmrule.needs', { name: componentName(s, t), needs: reqNames(s.needs_missing) })}</span>
                                                                    {services.filter((item) => s.needs_missing?.includes(item.id) && item.is_installed === false && !item.not_offered).map((item) => (
                                                                        <button key={item.id} type="button" className="font-semibold text-primary underline max-sm:min-h-11" disabled={mutationControlsDisabled} onClick={() => setInstallTarget(item)} data-tool-needs-install={item.id}>{t('services.installTitle', { name: componentName(item, t) })}</button>
                                                                    ))}
                                                                    <button type="button" className="font-semibold text-primary underline max-sm:min-h-11" disabled={mutationControlsDisabled} onClick={() => openRemovalFlow(s)} data-tool-needs-remove="">{t('services.toolNeedsRemove', { name: componentName(s, t) })}</button>
                                                                </div>
                                                            ) : null}
                                                            {/* What "Clean up leftovers" is about, said on the
                                                                row only when the Panel's own record shows a
                                                                Roundcube install or removal that did not finish
                                                                (or a failed webmail attempt). The scan cannot tell
                                                                whether files are left, so the line says "may";
                                                                without a record the row says nothing and the
                                                                cleanup stays on the component's page (alpha.95
                                                                review).
                                                                Yalnız Panel'in kaydı bitmeyen bir kurulum ya da
                                                                kaldırma gösterdiğinde; kayıt yoksa satır susar. */}
                                                            {s.id === 'roundcube' && s.is_installed === false && webmailCleanupOffered && (
                                                                <div className="text-pretty text-xs text-fg-muted" data-webmail-leftovers={webmailCleanupNote}>
                                                                    {t(webmailCleanupNote === 'removal' ? 'services.cleanupWebmailRowNote.removal' : 'services.cleanupWebmailRowNote.install')}
                                                                </div>
                                                            )}
                                                            {/* The version is said under the description, only
                                                                where the scan knows it. The scan reads the
                                                                versions of the multi-version runtimes alone
                                                                (PHP-FPM, Node.js); a column of dashes for every
                                                                other component said nothing (owner's screens,
                                                                2026-10-17), so the desktop column is gone until
                                                                the installed package versions are read (open
                                                                roadmap item).
                                                                Sürüm, yalnız tarama bildiğinde açıklamanın altında
                                                                söylenir; masaüstü sütunu kaldırıldı. */}
                                                            {/* alpha.97: with the desktop column drawn, this
                                                                line is the phone's (as before alpha.95);
                                                                without it, the only place a version is said.
                                                                Sütun varsa bu satır telefonundur. */}
                                                            <RowVersion service={s} className={versionColumn ? 'xl:hidden' : ''} updateLocked={mutationControlsDisabled || componentOperation.locked} updateLockedReason={readinessMessage} />
                                                            {/* alpha.104: a PHP tool whose PHP version is not there
                                                                says why and where it is fixed, under its name.
                                                                PHP'si olmayan araç nedenini ve çaresini söyler. */}
                                                            {componentStateWord(s) === 'notReady' && phpBindingOf(s) && (
                                                                <p className="mt-0.5 text-xs text-fg-muted" data-row-not-ready="">
                                                                    {t(phpNotReadyHintKey(phpBindingOf(s)!), { version: phpBindingOf(s)!.version, extensions: phpBindingOf(s)!.proof_extensions.join(', '), modules: phpBindingOf(s)!.proof_extensions.join(' ') })}
                                                                </p>
                                                            )}
                                                            {/* alpha.118: ClamAV before its first signature
                                                                download: why, who acts, what next, how it resumes.
                                                                İlk imza indirmesinden önce ClamAV. */}
                                                            {componentStateWord(s) === 'waiting' && (
                                                                <p className="mt-0.5 text-xs text-fg-muted" data-row-waiting="">
                                                                    {t('services.waitingSignaturesHint')}
                                                                </p>
                                                            )}
                                                        </div>
                                                    </div>
                                                    {versionColumn && (
                                                        <div className="hidden min-w-0 xl:block" data-version-column="">
                                                            <RowVersion service={s} column />
                                                        </div>
                                                    )}
                                                    <div className="w-32 shrink-0 xl:w-auto">
                                                        {/* "Not checked yet" is information the operator
                                                            acts on, so it is fg-muted like a real status —
                                                            fg-subtle is for disabled and placeholder text
                                                            and must not carry meaning. Only the state we
                                                            actually verified as absent recedes.
                                                            "Henüz bakılmadı" operatörün üzerine hareket
                                                            ettiği bir bilgidir; bu yüzden gerçek bir durum
                                                            gibi fg-muted'tır. */}
                                                        <span className={`inline-flex items-center gap-1.5 text-sm ${s.is_installed === false ? 'text-fg-subtle' : rowStopped(s) || componentStateWord(s) === 'notReady' ? 'font-medium text-danger' : 'text-fg-muted'}`} data-row-state={componentStateWord(s)}>
                                                            {/* A tool has no daemon of ours; a runtime whose
                                                                copies have no units either (node — executed
                                                                only by per-site apps) reports status
                                                                "installed". For both, "installed" is the whole
                                                                truth. php-fpm HAS units and keeps
                                                                running/stopped: a dead php-fpm must still
                                                                raise the alarm (D-010/B3b).
                                                                Tool'un bize ait daemon'ı yok; kopyalarının
                                                                unit'i olmayan runtime da (node — onu yalnız
                                                                site başına uygulamalar çalıştırır) "installed"
                                                                durumu bildirir. İkisi için de "kurulu" tam
                                                                gerçektir. php-fpm'in unit'leri VARDIR ve
                                                                çalışıyor/durdu kalır: ölü php-fpm yine alarm
                                                                vermelidir (D-010/B3b). */}
                                                            {/* Four tones (alpha.94): running, stopped (the one
                                                                state that must stand out), not installed (a
                                                                hollow ring) and not checked.
                                                                Dört ton: çalışıyor, durdu, kurulu değil, bakılmadı. */}
                                                            {/* The installed bundle's dialogue says the same word
                                                                for each part (componentStateWord in
                                                                lib/serviceStatus.ts, alpha.101); the two are
                                                                held equal by ready-bundles-mounted.
                                                                Kurulu paket penceresi aynı sözü söyler. */}
                                                            <StatusDot tone={notChecked(s) ? 'unknown' : !s.is_installed ? 'idle' : componentStateWord(s) === 'notReady' ? 'danger' : componentStateWord(s) === 'waiting' ? 'unknown' : (running || s.kind === 'tool' || s.status === 'installed') ? 'success' : 'danger'} />
                                                            {notChecked(s)
                                                                ? t('services.notChecked')
                                                                : s.installed_evidence === 'carried'
                                                                ? t(s.is_installed ? 'services.carried.on' : 'services.carried.off')
                                                                : !s.is_installed
                                                                ? t('services.notInstalled')
                                                                : componentStateWord(s) === 'notReady'
                                                                  ? t('services.phpNotReady')
                                                                  : componentStateWord(s) === 'waiting'
                                                                  ? t('services.waitingSignatures')
                                                                  : s.kind === 'tool' || s.status === 'installed'
                                                                    ? t('services.installedLabel')
                                                                    : running
                                                                      ? t('services.running')
                                                                      : t('services.stopped')}
                                                        </span>

                                                    </div>
                                                    <fieldset
                                                        disabled={mutationControlsDisabled}
                                                        aria-busy={pageControlsBusy}
                                                        /* relative: the row link stretches a pseudo-element
                                                           across the whole row, so every real control has to
                                                           sit above it or it would be unclickable.
                                                           relative: satır bağlantısı sözde-elemanını bütün
                                                           satıra yayar; gerçek denetimler onun üstünde
                                                           durmalıdır, yoksa tıklanamazlar. */
                                                        className="relative ml-auto flex min-w-0 flex-wrap items-center justify-end gap-1 border-0 p-0 max-sm:ml-0 max-sm:w-full max-sm:justify-start"
                                                    >
                                                    {!s.is_installed ? (
                                                    <>
                                                    {/* An interrupted uninstall can leave Roundcube application
                                                        data after the package scan says it is not installed. Keep
                                                        cleanup reachable across reloads, independently of install
                                                        and repair availability. */}
                                                    {/* Nothing to offer about a component nobody has looked
                                        at: an Install button here would be a guess, and a
                                        "conflicts with" or "requires" badge would be a claim
                                        about an inventory that was never taken. The check
                                        itself is the notice above the list, and Rescan in the
                                        page header — one action, not thirty identical ones.
                                        Kimsenin bakmadığı bir bileşen hakkında sunulacak bir
                                        şey yok: buradaki Kur düğmesi tahmin, "çakışıyor" ya
                                        da "gerekli" rozeti ise hiç yapılmamış bir envanter
                                        hakkında iddia olurdu. */}
                                    {/* alpha.122: a conflict is said first, for every
                                        component (Apache beside Nginx, Exim beside Postfix,
                                        PowerDNS beside BIND); then the engines chosen
                                        elsewhere point there.
                                        Önce çakışma söylenir; sonra başka yerde seçilen motorlar oraya yönlendirir. */}
                                    {notChecked(s) ? null : s.conflict_with ? (
                                                            <span
                                                                title={t('services.conflictHint', { name: s.conflict_with })}
                                                                className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 py-1.5 text-xs font-medium text-fg-subtle"
                                                                data-row-conflict={s.conflict_with}
                                                            >
                                                                <span><KeepWords text={t('services.conflictWith', { name: s.conflict_with })} /></span>
                                                            </span>
                                                        ) : (s.id === 'pdns' || s.id === 'bind') ? (
                                                            <button
                                                                type="button"
                                                                onClick={() => navigate('/dns-infrastructure')}
                                                                title={t('services.manageDNSEngineHint')}
                                                                className={rowButtonClass}
                                                            >
                                                                <Settings className="h-3.5 w-3.5" />
                                                                {t('services.manageDNSEngine')}
                                                            </button>
                                                        ) : s.not_offered_kind === 'integration' && s.id === 'vsftpd' ? (
                                                            /* The why is visible text, not only a tooltip (alpha.114). */
                                                            <span className="flex max-w-xs flex-col items-end gap-1 text-right" data-builtin-sftp="">
                                                                <button
                                                                    type="button"
                                                                    onClick={() => navigate('/domains')}
                                                                    aria-describedby={`builtin-sftp-${s.id}`}
                                                                    className="inline-flex items-center gap-1.5 rounded-lg border border-primary/30 bg-primary/10 px-3 py-1.5 text-xs font-semibold text-primary transition-colors hover:bg-primary/15 disabled:cursor-not-allowed disabled:opacity-50"
                                                                >
                                                                    {t('services.useBuiltInSFTP')}
                                                                    <ChevronRight className="h-3.5 w-3.5" />
                                                                </button>
                                                                <span id={`builtin-sftp-${s.id}`} className="text-pretty text-xs text-fg-muted">{t('services.useBuiltInSFTPHint')}</span>
                                                            </span>
                                                        ) : s.not_offered && s.installed_evidence !== 'carried' ? (
                                                            /* Honest instead of a dead Install button that
                                                               fails late in the agent (spamassassin on Arch,
                                                               netdata on Debian). The full per-distro list
                                                               lives in docs/DISTRO-SUPPORT.
                                                               Agent'ta geç patlayan ölü bir Kur düğmesi yerine
                                                               dürüstlük (Arch'ta spamassassin, Debian'da
                                                               netdata). Dağıtım başına tam liste
                                                               docs/DISTRO-SUPPORT içinde. */
                                                            /* Slice S4: the PHP database tools are replaced by
                                                               the database tool, not waiting for an integration. */
                                                            <span
                                                                title={replacedByDatabaseTool(s.id)
                                                                    ? t('services.replacedByDatabaseToolHint')
                                                                    : s.not_offered_kind === 'integration'
                                                                    ? t('services.integrationPendingHint')
                                                                    : (s.not_offered_reason || t('services.notOfferedHint'))}
                                                                className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface-2 px-3 py-1.5 text-xs font-medium text-fg-subtle"
                                                                data-replaced={replacedByDatabaseTool(s.id) ? s.id : undefined}
                                                            >
                                                                {replacedByDatabaseTool(s.id)
                                                                    ? t('services.replacedByDatabaseTool')
                                                                    : s.not_offered_kind === 'integration'
                                                                    ? t('services.integrationPending')
                                                                    : t('services.notOffered')}
                                                            </span>
                                                        ) : s.installed_evidence === 'carried' ? (
                                                            /* Slice S3 (decision f): the database tool comes with the
                                                               panel; one action turns it on, as on the card, and only
                                                               when the panel says it can (can_turn_on). Otherwise its
                                                               lines say why and what to do; in a build without its
                                                               program or screens too (fix round 1, MINOR 1: not the
                                                               shared "not offered" label and its package hint).
                                                               Veritabanı aracı tek eylemle çalıştırılır; yalnız panel
                                                               izin verdiğinde. */
                                                            s.dbmanager?.can_turn_on === true || s.dbmanager?.can_turn_off === true ? (
                                                                <span className="inline-flex flex-wrap items-center gap-2">
                                                                    {s.dbmanager?.can_turn_on === true && (
                                                                        <button type="button" onClick={() => void startInstall({ serviceId: s.id, name: componentName(s, t) })} disabled={busy === s.id} className={rowButtonClass} data-row-turn-on="">
                                                                            <Play className="h-3.5 w-3.5" aria-hidden="true" />
                                                                            {t('services.carried.turnOn')}
                                                                        </button>
                                                                    )}
                                                                    {/* Fix round 1 (decision 2): a tool that is only partly
                                                                       turned on can also be turned off from here.
                                                                       Kısmen çalıştırılmış araç buradan kapatılabilir de. */}
                                                                    {s.dbmanager?.can_turn_off === true && (
                                                                        <button type="button" onClick={() => openRemovalFlow(s)} disabled={busy === s.id} className={rowButtonClass} data-row-turn-off="">
                                                                            <Power className="h-3.5 w-3.5" aria-hidden="true" />
                                                                            {t('services.carried.turnOff')}
                                                                        </button>
                                                                    )}
                                                                </span>
                                                            ) : null
                                                        ) : s.category === 'email' && mailSetupParts.has(s.id) ? (
                                                            /* alpha.122: a mail engine comes with a mail setup
                                                               (Core Mail, Webmail, Spam-Protected Mail), whose
                                                               chips head this category.
                                                               Posta motoru bir posta kurulumuyla gelir. */
                                                            <button type="button" onClick={showMailSetup} title={t('services.mailSetupHint')} className={rowButtonClass} data-row-mail-setup="">
                                                                <Mail className="h-3.5 w-3.5" aria-hidden="true" />
                                                                {t('services.mailSetupLink')}
                                                            </button>
                                                        ) : s.requires_missing && s.requires_missing.length > 0 && isTarballRuntime(s) ? (
                                                            /* alpha.123 (D-045): Install opens what it needs first,
                                                               each with its own Install button.
                                                               Kur, önce gerekenleri kendi Kur düğmeleriyle açar. */
                                                            <button
                                                                type="button"
                                                                onClick={() => setNeedsTarget(s)}
                                                                title={t('services.requiresHint', { names: reqNames(s.requires_missing) })}
                                                                className={rowButtonClass}
                                                                data-row-needs={s.id}
                                                            >
                                                                {/* A name such as PHP-FPM never breaks at its
                                                                    hyphen (owner's screens, 2026-10-17).
                                                                    PHP-FPM gibi bir ad kısa çizgisinden bölünmez. */}
                                                                <span><KeepWords text={t('services.requiresLabel', { names: reqNames(s.requires_missing) })} /></span>
                                                            </button>
                                                        ) : (
                                                        <button
                                                            /* A tarball runtime (node) is not an apt/pacman
                                                               package — Install opens the version drawer,
                                                               where versions come from upstream.
                                                               Tarball runtime (node) apt/pacman paketi değil —
                                                               Kur, sürüm çekmecesini açar; sürümler kaynaktan
                                                               gelir. */
                                                            onClick={() => (isTarballRuntime(s) ? toggleDrawer(s.id) : setInstallTarget(s))}
                                                            disabled={busy === s.id}
                                                            className={rowButtonClass}
                                                        >
                                                            <DownloadCloud className="h-3.5 w-3.5" />
                                                            {busy === s.id ? t('services.installing') : t('services.install')}
                                                        </button>
                                                        )
                                                    }
                                                    {/* A neutral secondary button (alpha.95): the red
                                                        stays on the confirmation, which lists what is
                                                        removed.
                                                        Nötr ikincil düğme; kırmızı, neyin silineceğini
                                                        sayan onaydadır. */}
                                                    {s.id === 'roundcube' && webmailCleanupOffered && (
                                                    <button
                                                        type={'button'}
                                                        onClick={() => openWebmailCleanupDialog(s)}
                                                        disabled={mutationControlsDisabled || busy === s.id}
                                                        title={t('services.cleanupWebmailHint')}
                                                        className={rowButtonClass}
                                                        data-webmail-cleanup=""
                                                    >
                                                        <Trash2 className={'h-3.5 w-3.5'} aria-hidden="true" />
                                                        {t('services.cleanupWebmailRow')}
                                                    </button>
                                                    )}
                                                    </>
                                                    ) : (s.id === 'pdns' || s.id === 'bind') ? (
                                                    <button
                                                        type="button"
                                                        onClick={() => navigate('/dns-infrastructure')}
                                                        title={t('services.manageDNSEngineHint')}
                                                        className={rowButtonClass}
                                                    >
                                                        <Settings className="h-3.5 w-3.5" />
                                                        {t('services.manageDNSEngine')}
                                                    </button>
                                                    ) : (
                                                    <>
                                                    {/* Inline start/stop belongs to `service` alone. A tool
                                                        (phpMyAdmin) has no unit at all; a runtime has one unit
                                                        PER VERSION, so a single Stop button would be a lie —
                                                        stop which PHP? Its controls live in the version drawer,
                                                        one row per version. Neither is a special case bolted on:
                                                        it falls out of Kind (D-010).
                                                        Satır içi başlat/durdur yalnız `service`indir. Tool'un
                                                        (phpMyAdmin) hiç unit'i yoktur; runtime'ın SÜRÜM BAŞINA
                                                        bir unit'i vardır, tek bir Durdur düğmesi yalan olurdu —
                                                        hangi PHP durdurulacak? Onun denetimi sürüm çekmecesinde,
                                                        sürüm başına bir satırdadır. İkisi de sonradan eklenmiş
                                                        özel durum değil: Kind'den düşer (D-010). */}
                                                    {/* Contextual: only actions that make sense for the current
                                                        state — no Stop on a stopped service, no Start on a running
                                                        one. / Bağlama duyarlı: yalnız mevcut duruma anlamlı gelen
                                                        eylemler — durmuşta Durdur, çalışanda Başlat gösterilmez. */}
                                                    {s.kind === 'service' && (running ? (
                                                    <>
                                                    <ActionIcon
                                                        title={t('services.restart')}
                                                        onClick={() => requestComponentAction({ kind: 'service', service: s, action: 'restart' })}
                                                        disabled={busy === s.id}
                                                        tone="warning"
                                                    >
                                                        <RotateCw className="h-4 w-4" />
                                                    </ActionIcon>
                                                    <ActionIcon
                                                        title={t('services.stop')}
                                                        onClick={() => requestComponentAction({ kind: 'service', service: s, action: 'stop' })}
                                                        disabled={busy === s.id}
                                                        tone="danger"
                                                    >
                                                        {/* A stop sign in a circle: the empty square of
                                                            alpha.94 read as a checkbox on the owner's
                                                            screens (2026-10-17).
                                                            Daire içinde dur işareti; boş kare onay kutusu
                                                            gibi okunuyordu. */}
                                                        <StopCircle className="h-4 w-4" aria-hidden="true" />
                                                    </ActionIcon>
                                                    </>
                                                    ) : s.not_offered ? (
                                                    /* A legacy installation whose automatic integration is
                                                       deliberately closed must remain manageable. Starting it
                                                       is the only honest action because Repair is not supported. */
                                                    <ActionIcon
                                                        title={t('services.start')}
                                                        onClick={() => requestComponentAction({ kind: 'service', service: s, action: 'start' })}
                                                        disabled={busy === s.id}
                                                        tone="success"
                                                    >
                                                        <Play className="h-4 w-4" aria-hidden="true" />
                                                    </ActionIcon>
                                                    ) : (
                                                    /* A stopped supported service may be a partial install.
                                                       Re-running the durable idempotent install path repairs
                                                       packages, configuration, helpers and readiness under the
                                                       same full-page operation lock. */
                                                    <ActionIcon
                                                        title={s.repair_available ? t('services.repair') : t('services.repairUnavailable')}
                                                        onClick={() => requestComponentAction({ kind: 'repair', service: s })}
                                                        disabled={busy === s.id || !s.repair_available}
                                                        tone="warning"
                                                    >
                                                        <RotateCw className="h-4 w-4" />
                                                    </ActionIcon>
                                                    ))}
                                                    {/* Roundcube repair reuses the durable install operation. It is
                                                        an ordinary action, drawn like Manage; amber only when the
                                                        server reports a webmail problem (2026-10-16).
                                                        Roundcube onarımı olağan bir eylemdir; yalnız sunucu webmail
                                                        sorunu bildirdiğinde sarı çizilir. */}
                                                    {/* Only when the server reports a webmail problem;
                                                        otherwise webmail repair lives in the Webmail
                                                        bundle's dialogue (alpha.95).
                                                        Yalnız sunucu webmail sorunu bildirdiğinde;
                                                        yoksa onarım Web postası paketinin penceresindedir. */}
                                                    {s.kind === 'tool' && s.id === 'roundcube' && webmailProblem && (
                                                    <WebmailRepairButton
                                                        problem={webmailProblem}
                                                        onClick={() => requestComponentAction({ kind: 'repair', service: s })}
                                                        disabled={mutationControlsDisabled || busy === s.id || !s.repair_available}
                                                        title={s.repair_available ? t('services.repairWebmail') : t('services.repairUnavailable')}
                                                        label={t('services.repairWebmail')}
                                                    />
                                                    )}
                                                    {/* The version drawer is where a runtime's per-version
                                                        state and controls live (B3b) — and, for a tarball
                                                        runtime, where installing a version lives too.
                                                        Sürüm çekmecesi, runtime'ın sürüm başına durum ve
                                                        denetiminin yaşadığı yerdir (B3b) — tarball runtime'da
                                                        sürüm kurmak da orada yaşar. */}
                                                    {s.kind === 'runtime' && (
                                                    <button
                                                        onClick={() => toggleDrawer(s.id)}
                                                        className={`ml-1 ${rowButtonClass}`}
                                                    >
                                                        {openDrawers.has(s.id) ? <ChevronDown className="h-3.5 w-3.5" /> : <ChevronRight className="h-3.5 w-3.5" />}
                                                        {t('services.versionsToggle')}
                                                        <span className="rounded bg-surface-2 px-1 font-mono text-xs text-fg-subtle">{versionCount(s)}</span>
                                                    </button>
                                                    )}
                                                    {/* Manage: extensions/config pages. A tool has nothing to
                                                        manage, except a PHP tool, whose PHP version is chosen
                                                        there (alpha.104). / Yönet: uzantı/ayar sayfaları.
                                                        Tool'un yönetecek şeyi yoktur; PHP aracının PHP sürümü
                                                        orada seçilir. */}
                                                    {(s.kind !== 'tool' || phpToolForService(s.id) !== null) && (
                                                    <button
                                                        onClick={() => onManageService?.(s.id, s.versions)}
                                                        className={`ml-1 ${rowButtonClass}`}
                                                    >
                                                        <Settings className="h-3.5 w-3.5" />
                                                        {t('services.manage')}
                                                    </button>
                                                    )}
                                                    {/* A tarball runtime has no whole-service package to
                                                        purge; removal is per version and lands with the
                                                        usage ledger (B3d) — no delete offered until it can
                                                        refuse "in use by 3 sites".
                                                        Tarball runtime'ın purge edilecek bütün-servis paketi
                                                        yok; kaldırma sürüm başınadır ve kullanım defteriyle
                                                        gelir (B3d) — "3 site kullanıyor" diye reddedemeyen
                                                        silme sunulmaz. */}
                                                    {!isTarballRuntime(s) && s.installed_evidence !== 'carried' && (
                                                    <ActionIcon
                                                        title={t('services.uninstall')}
                                                        onClick={() => openRemovalFlow(s)}
                                                        tone="danger"
                                                    >
                                                        <Trash2 className="h-4 w-4" aria-hidden="true" />
                                                    </ActionIcon>
                                                    )}
                                                    {/* The tool the release carries is turned off, not removed (integration of slice S3, decision f). */}
                                                    {s.installed_evidence === 'carried' && (
                                                    <ActionIcon title={t('services.carried.turnOff')} onClick={() => openRemovalFlow(s)} tone="danger">
                                                        <Power className="h-4 w-4" aria-hidden="true" />
                                                    </ActionIcon>
                                                    )}
                                                    </>
                                                    )}
                                                    </fieldset>
                                                    {s.kind === 'runtime' && openDrawers.has(s.id) && (
                                                        <div className="basis-full xl:col-span-full">
                                                        <VersionDrawer
                                                            service={s}
                                                            busy={busy}
                                                            mutationDisabled={mutationControlsDisabled}
                                                            onInstanceAction={(serviceId, unit, action) => {
                                                                const target = services.find((candidate) => candidate.id === serviceId);
                                                                if (target) requestComponentAction({ kind: 'instance', service: target, unit, action });
                                                            }}
                                                            onVersionInstalled={scan}
                                                            onStateUnverified={handleStateRefreshFailure}
                                                            onInstallPackage={(pkg, version) => {
                                                                requestComponentAction({ kind: 'install-package', service: s, pkg, version });
                                                                return Promise.resolve(false);
                                                            }}
                                                            onInstallNode={(version) => {
                                                                requestComponentAction({ kind: 'install-node', service: s, version });
                                                                return Promise.resolve(false);
                                                            }}
                                                            removeRequest={versionRemoveRequest?.serviceId === s.id ? versionRemoveRequest : null}
                                                            onRemoveRequestTaken={() => setVersionRemoveRequest(null)}
                                                            onRemoveComponent={removeComponentById}
                                                            onRemoveWhole={() => openUninstallDialog(s)}
                                                        />
                                                        </div>
                                                    )}
                                                </li>
                                            );
                                        })}
                                    </ul>
                                )}
                            </section>
                        );
                    })}
                </div>
                )}
                </>
            )}

            <fieldset
                disabled={mutationControlsDisabled}
                aria-busy={pageControlsBusy}
                className="min-w-0 border-0 p-0"
            >
                {installTarget && (
                    <InstallServiceDialog
                        service={installTarget}
                        busy={busy === installTarget.id}
                        onCancel={() => setInstallTarget(null)}
                        services={services}
                        onConfirm={(pkg, confirmed, together, phpVersion) => doInstall(installTarget, pkg, confirmed, together, phpVersion)}
                    />
                )}
                {profileTarget && mailThroughSetup && (
                    // A finished setup takes mail in place (alpha.114): the
                    // mail-only extension asks the mail name only and shows
                    // its steps, progress and outcome in this dialog.
                    <Suspense fallback={null}><MailSetupDialog
                        profile={{ id: profileTarget.id, name: profileTarget.name }}
                        profileName={mailProfileName(profileTarget, t)}
                        savedHostname={mailHostname?.source === 'saved' ? mailHostname.hostname : undefined}
                        onClose={() => { setProfileTarget(null); void loadServices(); }}
                    /></Suspense>
                )}
                {profileTarget && !mailThroughSetup && (
                    <MailProfileInstallDialog
                        profile={profileTarget}
                        services={services}
                        mailHostname={mailHostname}
                        repair={profileRepair}
                        freshInstall={profileFreshInstall}
                        onCancel={() => setProfileTarget(null)}
                        onConfirm={(chosen) => void installProfile(chosen)}
                    />
                )}
                {bundleTarget && (
                    <BundleInstallDialog
                        bundle={bundleTarget}
                        services={services}
                        continuing={bundleSequence.run?.bundleId === bundleTarget.id && bundleSequence.run.phase === 'stopped'}
                        previous={bundleSequence.run?.bundleId === bundleTarget.id && bundleSequence.run.phase === 'stopped' ? bundleSequence.run.choices : undefined}
                        onCancel={() => setBundleTarget(null)}
                        onConfirm={confirmComponentBundle}
                    />
                )}
                {versionChoice && (
                    <RemoveWhichVersionDialog
                        service={versionChoice}
                        onCancel={() => setVersionChoice(null)}
                        onPickVersion={(version) => chooseVersionRemoval(versionChoice, version)}
                        onPickAll={() => { const target = versionChoice; setVersionChoice(null); openUninstallDialog(target); }}
                    />
                )}
                {uninstallTarget && (
                    <UninstallServiceDialog
                        key={uninstallTarget.id}
                        service={uninstallTarget}
                        busy={busy === uninstallTarget.id}
                        error={uninstallError}
                        retryCleanup={retryCleanup}
                        cleanupAttempt={cleanupAttempt}
                        onCancel={closeUninstallDialog}
                        onConfirm={(also) => doUninstall(uninstallTarget, also)}
                        progress={removalProgress}
                        onRemoveComponent={busy === uninstallTarget.id ? undefined : removeComponentById}
                        nameOf={(id) => componentName(services.find((service) => service.id === id) ?? id, t)}
                        bundleNameOf={(id, nameCode) => {
                            const bundle = bundles.find((candidate) => candidate.id === id);
                            if (bundle) return bundleName(bundle, t, (componentId) => componentName(services.find((service) => service.id === componentId) ?? componentId, t));
                            const key = `services.bundles.name.${nameCode}` as TranslationKey;
                            const said = t(key);
                            return said === key ? t('services.removal.bundleUnnamed') : said;
                        }}
                    />
                )}
                {needsTarget && (
                    <InstallNeedsDialog
                        service={{ ...needsTarget, name: componentName(needsTarget, t) }}
                        missing={needsTarget.requires_missing ?? []}
                        services={services.map((item) => ({ ...item, name: componentName(item, t) }))}
                        roleName={(token) => (REQ_ROLE_KEYS[token] ? t(REQ_ROLE_KEYS[token] as TranslationKey) : null)}
                        onInstall={(id) => {
                            const next = services.find((item) => item.id === id);
                            setNeedsTarget(null);
                            if (next) {
                                if (isTarballRuntime(next)) toggleDrawer(next.id);
                                else setInstallTarget(next);
                            }
                        }}
                        onCancel={() => setNeedsTarget(null)}
                    />
                )}
            </fieldset>
            {pendingAction && (
                <ComponentActionConfirmationDialog
                    action={pendingAction}
                    confirmDisabled={hostMutationReadiness?.ready !== true || stateUnverified}
                    onCancel={() => setPendingAction(null)}
                    onConfirm={(confirmed) => void confirmComponentAction(confirmed)}
                />
            )}
        </div>
    );
}

// Lifecycle, repair and extra-runtime changes never run from the first click.
// This dialog names the target and immediate effect; package installs that
// need richer package/version detail keep their dedicated dialogs.
// Yaşam döngüsü, onarım ve ek runtime değişiklikleri ilk tıklamayla çalışmaz.
// Bu pencere hedefi ve doğrudan etkiyi açıklar; paket/sürüm ayrıntısı gereken
// kurulumlar kendi ayrıntılı pencerelerini kullanmaya devam eder.
function ComponentActionConfirmationDialog({
    action,
    confirmDisabled,
    onCancel,
    onConfirm,
}: {
    action: PendingComponentAction;
    confirmDisabled: boolean;
    onCancel: () => void;
    onConfirm: (confirmed: string[]) => void;
}) {
    const { t } = useI18n();
    // alpha.108 (owner finding): a package install from the version list or a
    // repair shows the package manager's simulation, and notable or vendor
    // packages hold Install until the owner confirms them, as every other
    // install path does.
    // Sürüm listesinden kurulum ve onarım da benzetimi gösterir.
    const previewURL = action.kind === 'install-package'
        ? installPreviewURL([{ id: action.service.id, package: action.pkg }])
        : action.kind === 'repair' && action.service.id !== 'roundcube'
            ? installPreviewURL([{ id: action.service.id, ...(action.service.repair_package ? { package: action.service.repair_package } : {}) }])
            : null;
    const preview = useRemote(previewURL, decodeInstallPreview);
    const [acknowledgedFor, setAcknowledgedFor] = useState<string | null>(null);
    const ackKey = installPreviewAckKey(previewURL, preview);
    const gate = installPreviewGate(previewURL ? preview : null, ackKey !== null && acknowledgedFor === ackKey);
    const actionName = action.kind === 'service' || action.kind === 'instance'
        ? action.action
        : action.kind === 'repair'
            ? 'repair'
            : 'install';
    const targetName = action.kind === 'instance'
        ? `${componentName(action.service, t)} (${action.unit})`
        : action.kind === 'install-package'
            ? `${componentName(action.service, t)} ${action.version}`
            : action.kind === 'install-node'
                ? `Node ${action.version}`
                : componentName(action.service, t);
    const icon = actionName === 'start'
        ? Play
        : actionName === 'stop'
            ? StopCircle
            : actionName === 'install'
                ? DownloadCloud
                : RotateCw;
    const Icon = icon;

    return (
        <Dialog
            id='component-action-confirm'
            iconSlot={
                <span className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-lg ${
                    actionName === 'stop' ? 'bg-danger/10 text-danger' : 'bg-primary/10 text-primary'
                }`}>
                    <Icon className='h-5 w-5' fill={actionName === 'start' || actionName === 'stop' ? 'currentColor' : 'none'} />
                </span>
            }
            title={t(`services.confirm.${actionName}.title` as Parameters<typeof t>[0], { name: targetName })}
            description={t(`services.confirm.${actionName}.description` as Parameters<typeof t>[0], { name: targetName })}
            onDismiss={onCancel}
            actions={
                <>
                    <Button variant='secondary' autoFocus onClick={onCancel}>
                        {t('common.cancel')}
                    </Button>
                    <Button
                        variant={actionName === 'stop' ? 'danger' : 'primary'}
                        icon={icon}
                        disabled={confirmDisabled || (previewURL !== null && gate.hold)}
                        onClick={() => onConfirm(previewURL ? gate.confirmed : [])}
                    >
                        {t(`services.confirm.${actionName}.button` as Parameters<typeof t>[0], { name: targetName })}
                    </Button>
                </>
            }
        >
            {previewURL && (
                <InstallPreviewNotes
                    handle={preview}
                    acknowledged={ackKey !== null && acknowledgedFor === ackKey}
                    onAcknowledge={(value) => setAcknowledgedFor(value ? ackKey : null)}
                    componentLabel={(id) => componentName(id, t)}
                    avoidable={action.kind === 'install-package'}
                    selected={targetName}
                />
            )}
        </Dialog>
    );
}

function MailProfileInstallDialog({
    profile,
    services,
    mailHostname,
    repair = false,
    freshInstall = false,
    onCancel,
    onConfirm,
    throughSetup,
}: {
    profile: ManagedMailProfile;
    services: ManagedService[];
    mailHostname: MailHostnameIdentity | null;
    onCancel: () => void;
    onConfirm: (mailHostname: string) => void;
    /** Opened from a bundle's Repair: the repair form, whatever the state. */
    repair?: boolean;
    /** Opened from a bundle chip that says Install: the install form. */
    freshInstall?: boolean;
    // Present on a server whose guided setup has finished: the profile is
    // added to an extension of that setup and reviewed there (2026-10-16).
    throughSetup?: (mailHostname: string) => Promise<TranslationKey | null>;
}) {
    const { t } = useI18n();
    const [acknowledged, setAcknowledged] = useState(false);
    // A saved name can be corrected here (2026-10-16). What changes with it is
    // said before anything is confirmed.
    // Kayitli ad burada duzeltilebilir; neyin degisecegi onaydan once soylenir.
    const [editingName, setEditingName] = useState(false);
    const [routeBusy, setRouteBusy] = useState(false);
    const [routeError, setRouteError] = useState<TranslationKey | null>(null);
    // A refusal is said under the name, at the end of the dialog's scrolling
    // body; on a phone that is below what is shown, so it is brought into view
    // (2026-10-16). / Ret nedeni gorunur alana alinir.
    const routeErrorRef = useRef<HTMLParagraphElement>(null);
    useEffect(() => {
        if (routeError) routeErrorRef.current?.scrollIntoView?.({ block: 'nearest' });
    }, [routeError]);
    // The server is only asked for a name when it does not already carry a
    // fully qualified one. A server that does is stated as a fact and left
    // alone. / Sunucudan bir ad yalniz zaten tam nitelikli bir ad tasimiyorsa
    // istenir. Tasiyan bir sunucu bir olgu olarak soylenir ve ona dokunulmaz.
    const hostnameSettled = mailHostname?.source === 'saved' && canonicalMailHostname(mailHostname.hostname) !== null;
    const [hostnameDraft, setHostnameDraft] = useState(mailHostname?.hostname ?? '');
    const [hostnameTouched, setHostnameTouched] = useState(false);
    const canonicalHostname = canonicalMailHostname(hostnameDraft);
    const hostnameInvalid = hostnameDraft.trim() !== '' && canonicalHostname === null;
    const nameFixed = hostnameSettled && !editingName;
    const hostnameReady = nameFixed || canonicalHostname !== null;
    const savedName = hostnameSettled ? mailHostname?.hostname ?? '' : '';
    const renaming = hostnameSettled && editingName && canonicalHostname !== null && canonicalHostname !== savedName;
    const chosenName = nameFixed ? '' : canonicalHostname ?? '';
    const reviewInSetup = async () => {
        if (!throughSetup || routeBusy || !hostnameReady) return;
        setRouteBusy(true); setRouteError(null);
        const problem = await throughSetup(chosenName === savedName ? '' : chosenName);
        setRouteBusy(false);
        if (problem) setRouteError(problem);
    };
    // Only a name the panel derived is worth attributing; a name that simply
    // came from the operating system is not a suggestion.
    // Yalniz panelin turettigi bir ad kaynagiyla anilmaya deger; isletim
    // sisteminden gelen bir ad bir oneri degildir.
    const suggestionSource = mailHostname
        && mailHostname.source !== ''
        && mailHostname.source !== 'os_hostname'
        ? mailHostname.source
        : null;
    const hostnameInputRef = useRef<HTMLInputElement>(null);
    const [candidateVersions, setCandidateVersions] = useState<Record<string, string>>({});
    const [candidatesLoading, setCandidatesLoading] = useState(true);
    const acknowledgementRef = useRef<HTMLInputElement>(null);
    const components = profile.services
        .map((id) => services.find((service) => service.id === id))
        .filter((service): service is ManagedService => Boolean(service));
    const mode = repair ? 'repair' : freshInstall || profile.status === 'available'
        ? 'install'
        : profile.status === 'partial'
            ? 'continue'
            : 'repair';
    const ports = Array.from(new Set(components.flatMap((service) => service.ports ?? []))).sort();
    const restarted = components
        .filter((service) => service.kind === 'service')
        .map((service) => componentName(service, t));

    useEffect(() => {
        // The first thing to do is the first thing focused: on a server that
        // still needs a name, that is the name field.
        // Yapilacak ilk sey, odaklanan ilk seydir: hala bir ada ihtiyaci olan
        // bir sunucuda bu, ad alanidir.
        // Escape belongs to the shared dialogue now, so it is not repeated here.
        // Escape artik paylasilan diyaloga aittir; burada tekrarlanmaz.
        if (hostnameInputRef.current) hostnameInputRef.current.focus();
        else acknowledgementRef.current?.focus();
    }, []);

    useEffect(() => {
        let cancelled = false;
        const packageComponents = components.filter((service) =>
            !service.is_installed && (service.packages?.length ?? 0) > 0);
        if (packageComponents.length === 0) {
            setCandidateVersions({});
            setCandidatesLoading(false);
            return () => {
                cancelled = true;
            };
        }
        setCandidatesLoading(true);
        void Promise.all(packageComponents.map(async (service) => {
            try {
                const response = await fetch(`/api/v1/service/candidate?id=${encodeURIComponent(service.id)}`);
                if (!response.ok) return [service.id, ''] as const;
                const value: unknown = await response.json();
                if (!value || typeof value !== 'object') return [service.id, ''] as const;
                const version = (value as Record<string, unknown>).version;
                return [service.id, typeof version === 'string' ? version : ''] as const;
            } catch {
                return [service.id, ''] as const;
            }
        })).then((entries) => {
            if (!cancelled) setCandidateVersions(Object.fromEntries(entries));
        }).finally(() => {
            if (!cancelled) setCandidatesLoading(false);
        });
        return () => {
            cancelled = true;
        };
        // The dialog is bound to one immutable verified catalogue snapshot.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [profile.id]);

    const componentVersion = (service: ManagedService) => {
        if (service.is_installed) {
            return service.versions.length > 0
                ? service.versions.join(', ')
                : t('services.mailProfiles.plan.installed');
        }
        if (service.id === 'roundcube') return t('services.mailProfiles.plan.roundcubeNewest');
        if (candidatesLoading) return '…';
        return candidateVersions[service.id] || t('services.mailProfiles.plan.repositoryCandidate');
    };
    const componentPackages = (service: ManagedService) => {
        if ((service.packages?.length ?? 0) > 0) return service.packages!.join(', ');
        if (service.id === 'roundcube') return 'Roundcube';
        return service.id;
    };

    return (
        <Dialog
            id='mail-profile-confirm'
            width='xl'
            title={t(`services.mailProfiles.plan.title.${mode}` as Parameters<typeof t>[0], { name: mailProfileName(profile, t) })}
            description={t('services.mailProfiles.plan.description')}
            onDismiss={onCancel}
            // While setup is asked to take the profile, the dialog stays and
            // nothing in it can change what was sent (2026-10-16).
            busy={routeBusy}
            footerLead={throughSetup ? undefined :
                <label className='flex cursor-pointer items-start gap-3 rounded-lg border border-border p-3'>
                    <input
                        ref={acknowledgementRef}
                        type='checkbox'
                        checked={acknowledged}
                        onChange={(event) => setAcknowledged(event.target.checked)}
                        className='mt-0.5 h-4 w-4 rounded-md border-border-strong text-primary'
                    />
                    <span className='text-sm leading-5 text-fg'>
                        {t('services.mailProfiles.plan.acknowledgement')}
                    </span>
                </label>
            }
            actions={
                <>
                    <Button variant='secondary' disabled={routeBusy} onClick={onCancel}>
                        {t('common.cancel')}
                    </Button>
                    {throughSetup ? (
                        <Button
                            variant='primary'
                            disabled={!hostnameReady || routeBusy}
                            loading={routeBusy}
                            onClick={() => void reviewInSetup()}
                        >
                            {t('services.mailProfiles.setupRoute.confirm')}
                        </Button>
                    ) : (
                        <Button
                            variant='primary'
                            icon={mode === 'install' ? DownloadCloud : RotateCw}
                            disabled={!acknowledged || !hostnameReady}
                            onClick={() => onConfirm(chosenName === savedName ? '' : chosenName)}
                        >
                            {t(`services.mailProfiles.plan.confirm.${mode}` as Parameters<typeof t>[0], { name: mailProfileName(profile, t) })}
                        </Button>
                    )}
                </>
            }
        >
                    <div className='mb-4 overflow-hidden rounded-xl border border-border'>
                        <div className='grid grid-cols-[minmax(0,1fr)_auto] gap-3 bg-surface-2 px-4 py-2 text-xs font-semibold text-fg-subtle'>
                            <span>{t('services.mailProfiles.plan.component')}</span>
                            <span>{t('services.mailProfiles.plan.version')}</span>
                        </div>
                        {components.map((service) => (
                            <div key={service.id} className='grid grid-cols-[minmax(0,1fr)_auto] gap-3 border-t border-border px-4 py-3'>
                                <div className='min-w-0'>
                                    <p className='text-sm font-medium text-fg'>{componentName(service, t)}</p>
                                    <p className='break-words font-mono text-xs text-fg-subtle'>{componentPackages(service)}</p>
                                </div>
                                <span className='max-w-52 text-right font-mono text-xs font-medium text-fg'>
                                    {componentVersion(service)}
                                </span>
                            </div>
                        ))}
                    </div>

                    <div className='mb-4 grid gap-3 sm:grid-cols-2'>
                        <div className='rounded-lg border border-border bg-surface-2/50 p-3'>
                            <p className='text-xs font-semibold text-fg'>{t('services.mailProfiles.plan.serviceImpact')}</p>
                            <p className='mt-1 text-xs leading-5 text-fg-muted'>
                                {restarted.length > 0
                                    ? t('services.mailProfiles.plan.restarts', { services: restarted.join(', ') })
                                    : t('services.mailProfiles.plan.noRestarts')}
                            </p>
                        </div>
                        <div className='rounded-lg border border-border bg-surface-2/50 p-3'>
                            <p className='text-xs font-semibold text-fg'>{t('services.mailProfiles.plan.firewallImpact')}</p>
                            <p className='mt-1 text-xs leading-5 text-fg-muted'>
                                {ports.length > 0
                                    ? t('services.mailProfiles.plan.ports', { ports: ports.join(', ') })
                                    : t('services.mailProfiles.plan.noPorts')}
                            </p>
                        </div>
                    </div>

                    {mode === 'repair' && (
                        // What Repair does, said before it is pressed: there is
                        // no read-only verification of a mail setup.
                        // Onar'ın ne yaptığı basılmadan söylenir.
                        <p className='mb-3 text-sm leading-6 text-fg' data-mail-profile-repair-hint=''>{t('services.mailProfiles.plan.repairHint')}</p>
                    )}
                    {throughSetup ? (
                        <div className='mb-4 rounded-lg border border-border bg-surface-2/50 p-3 text-xs leading-5 text-fg' data-mail-profile-route='setup'>
                            <p>{t('services.mailProfiles.setupRoute.note')}</p>
                        </div>
                    ) : (
                        <div className='mb-4 rounded-lg border border-warning-mark/60 bg-warning-mark/10 p-3 text-xs leading-5 text-fg-muted' data-mail-profile-route='direct'>
                            <p>{t('services.mailProfiles.plan.tls')}</p>
                            <p className='mt-1'>{t('services.mailProfiles.plan.partialProgress')}</p>
                            <p className='mt-1'>{t('services.mailProfiles.directRoute.note')}</p>
                        </div>
                    )}

                    <section className='mb-4 rounded-lg border border-border p-3'>
                        <p className='text-xs font-semibold text-fg'>
                            {t('services.mailProfiles.hostname.title')}
                        </p>
                        {nameFixed ? (
                            <div className='mt-1 flex flex-wrap items-baseline gap-x-3 gap-y-1'>
                                <p className='min-w-0 flex-1 text-xs leading-5 text-fg-muted'>
                                    {t('services.mailProfiles.hostname.settled', {
                                        hostname: mailHostname?.hostname ?? '',
                                    })}
                                </p>
                                <button
                                    type='button'
                                    data-mail-hostname-change=''
                                    disabled={routeBusy}
                                    onClick={() => { setHostnameDraft(savedName); setEditingName(true); }}
                                    className='min-h-9 text-xs font-medium text-primary underline underline-offset-4 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-60'
                                >
                                    {t('services.mailProfiles.hostname.change')}
                                </button>
                            </div>
                        ) : (
                            <>
                                <p id='mail-profile-hostname-hint' className='mt-1 text-xs leading-5 text-fg-muted'>
                                    {mailHostname?.current
                                        ? t('services.mailProfiles.hostname.hint', {
                                            current: mailHostname.current,
                                        })
                                        : t('services.mailProfiles.hostname.hintUnnamed')}
                                </p>
                                <label
                                    htmlFor='mail-profile-hostname'
                                    className='mt-3 block text-xs font-medium text-fg-muted'
                                >
                                    {t('services.mailProfiles.hostname.label')}
                                </label>
                                <input
                                    id='mail-profile-hostname'
                                    ref={hostnameInputRef}
                                    type='text'
                                    inputMode='url'
                                    autoComplete='off'
                                    spellCheck={false}
                                    value={hostnameDraft}
                                    disabled={routeBusy}
                                    placeholder={t('services.mailProfiles.hostname.placeholder')}
                                    aria-describedby='mail-profile-hostname-hint mail-profile-hostname-note'
                                    aria-invalid={hostnameInvalid || undefined}
                                    onChange={(event) => {
                                        setHostnameDraft(event.target.value);
                                        setHostnameTouched(true);
                                    }}
                                    className={`field-lg mt-1 rounded-lg border bg-surface px-3 py-1.5 font-mono text-sm text-fg placeholder:text-fg-subtle ${
                                        hostnameInvalid && hostnameTouched
                                            ? 'border-danger focus:border-danger'
                                            : 'border-border-strong focus:border-primary'
                                    }`}
                                />
                                {/* While a saved name is being changed, the note under the field
                                    says what the change does, so the field's description is that
                                    sentence (2026-10-16). / Ad degisirken alanin aciklamasi etkidir. */}
                                <p
                                    id='mail-profile-hostname-note'
                                    {...(renaming ? { 'data-mail-hostname-effects': '' } : {})}
                                    className={`mt-1 text-xs leading-5 ${
                                        hostnameInvalid && hostnameTouched ? 'text-danger' : renaming ? 'text-fg' : 'text-fg-muted'
                                    }`}
                                >
                                    {hostnameInvalid && hostnameTouched
                                        ? t('services.mailProfiles.hostname.invalid')
                                        : renaming
                                            ? t('services.mailProfiles.hostname.changeEffects', { old: savedName, new: canonicalHostname ?? '' })
                                            : canonicalHostname
                                                ? t('services.mailProfiles.hostname.rename', {
                                                    hostname: canonicalHostname,
                                                })
                                                : t('services.mailProfiles.hostname.invalid')}
                                </p>
                                {hostnameSettled && editingName && (
                                    <button
                                        type='button'
                                        disabled={routeBusy}
                                        onClick={() => { setEditingName(false); setHostnameDraft(savedName); setHostnameTouched(false); }}
                                        className='mt-2 min-h-9 text-xs font-medium text-primary underline underline-offset-4 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-60'
                                    >
                                        {t('services.mailProfiles.hostname.keep', { hostname: savedName })}
                                    </button>
                                )}
                                {suggestionSource && !editingName && canonicalHostname === mailHostname?.hostname && (
                                    // fg-subtle is the placeholder colour and carries no
                                    // meaning; where the name came from is information.
                                    // fg-subtle yer tutucu rengidir ve bir anlam taşımaz;
                                    // adın nereden geldiği ise bilgidir.
                                    <p className='mt-1 text-xs leading-5 text-fg-muted'>
                                        {t(`services.mailProfiles.hostname.source.${suggestionSource}` as Parameters<typeof t>[0])}
                                    </p>
                                )}
                            </>
                        )}
                    </section>
                    {routeError && (
                        <p ref={routeErrorRef} role='alert' className='mb-2 text-sm leading-6 text-fg' data-mail-profile-route-error=''>{t(routeError)}</p>
                    )}
        </Dialog>
    );
}

function InstallServiceDialog({
    service,
    services,
    busy,
    onCancel,
    onConfirm,
}: {
    service: ManagedService;
    services: readonly ManagedService[];
    busy: boolean;
    onCancel: () => void;
    onConfirm: (pkg: string | undefined, confirmed: string[], together: string[], phpVersion: string) => void;
}) {
    const { t } = useI18n();
    // alpha.124 (D-045 follow-up): what this component needs, at component
    // level, from the server's install plan. Missing requirements that can
    // be installed here are installed first, in the same operation.
    // Bu bileşenin bileşen düzeyinde gerektirdikleri.
    const planRead = useRemote(installPlanURL(service.id), decodeInstallPlan);
    const plan = planRead.remote.state === 'known' && !planRead.reading ? planRead.remote.value : null;
    const together = plan?.together ?? [];
    // A PHP tool chooses the installed PHP-FPM version it runs on: the
    // distribution's own when it is installed, otherwise the newest.
    const phpTool = PHP_VERSION_TOOLS.includes(service.id);
    const phpRow = services.find((item) => item.id === 'php-fpm');
    const phpVersions = phpTool && phpRow?.is_installed === true ? installedPHPVersions(phpRow.versions) : [];
    const phpDistribution = useRemote(phpVersions.length > 0 ? '/api/v1/service/candidate?id=php-fpm' : null, decodeCandidateVersion);
    const phpDefault = phpDistribution.remote.state === 'known' ? shortCandidate(phpDistribution.remote.value) : '';
    const [phpPicked, setPHPPicked] = useState('');
    const phpChosen = phpVersions.includes(phpPicked) ? phpPicked : defaultPHPVersion(phpVersions, phpDefault);
    // What the package manager would install right now, as the server reports
    // it: '' is the server saying it names no version; a read that failed is
    // neither a version nor "the distribution default".
    // Paket yöneticisinin şu an kuracağı, sunucunun bildirdiği hâliyle: ''
    // sunucunun sürüm adlandırmadığını söylemesidir; başarısız okuma ne sürümdür
    // ne de "dağıtım varsayılanı".
    const candidate = useRemote(`/api/v1/service/candidate?id=${encodeURIComponent(service.id)}`, decodeCandidateVersion);
    const version = candidate.remote.state === 'known' ? candidate.remote.value : '';

    // Managed vendor repo (e.g. PGDG): most services have none, so this whole
    // section simply does not render. When present, the admin can enable it and
    // pick a specific major version instead of the single one the distro froze.
    // selectedPkg === '' means "distro default" (install from the OS repo).
    // Yönetilen vendor deposu (örn. PGDG): çoğu servisin yok, o durumda bu bölüm
    // hiç render edilmez. Varsa, yönetici açıp dağıtımın dondurduğu tek sürüm
    // yerine belirli bir major seçebilir. selectedPkg === '' → "dağıtım
    // varsayılanı" (OS deposundan kur).
    const repoRead = useRemote(`/api/v1/repo?service_id=${encodeURIComponent(service.id)}`, decodeRepoInfo);
    // The repository block is drawn from the last answer; installing is offered
    // only on the answer as it is now. Until the server has said whether this
    // component needs a repository, and what state it is in, Install is off.
    // Depo bölümü son yanıttan çizilir; kurulum yalnız şimdiki yanıt üzerinde
    // sunulur. Sunucu bu bileşenin depoya ihtiyacı olup olmadığını ve deponun
    // durumunu söyleyene dek Kur kapalıdır.
    const repoObserved = lastKnown(repoRead.remote)?.value ?? null;
    const repo = repoObserved?.available ? repoObserved : null;
    const repoKnown = repoRead.remote.state === 'known' && !repoRead.reading;
    const [repoBusy, setRepoBusy] = useState(false);
    const [repoAction, setRepoAction] = useState<'enable' | 'disable' | null>(null);
    const [selectedPkg, setSelectedPkg] = useState<string>('');
    const repoError = repo?.error_code ? apiErrorText({ message: '', code: repo.error_code }, t, 'services.actionFailed') : '';

    // Enable/disable the vendor repo, then reflect the new state (and the
    // versions it now exposes) straight from the server's reply.
    // Vendor deposunu aç/kapat, sonra yeni durumu (ve açtığı sürümleri) doğrudan
    // sunucunun yanıtından yansıt.
    const toggleRepo = async (action: 'enable' | 'disable') => {
        setRepoBusy(true);
        try {
            const res = await fetch('/api/v1/repo', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ service_id: service.id, action }),
            });
            if (!res.ok) {
                showToast('error', apiErrorText(await readApiError(res), t, 'services.actionFailed'));
                return;
            }
            if (action === 'disable') setSelectedPkg('');
            // The state shown is the one the server reports after the change.
            await repoRead.retry();
        } catch {
            // No answer: whether the repository was changed is not known. It is
            // read again and nothing is sent a second time.
            // Yanıt yok: deponun değişip değişmediği bilinmiyor. Yeniden okunur;
            // hiçbir şey ikinci kez gönderilmez.
            showToast('error', t('common.resultUnknown'));
            await repoRead.retry();
        } finally {
            setRepoBusy(false);
        }
    };

    // alpha.105: the package manager's simulation of this install, read while
    // the dialogue is open; notable packages need the owner's confirmation.
    // Bu kurulumun benzetimi; dikkat çeken paketler onay ister.
    // The requirements installed together are part of the same check; a PHP
    // tool's chosen version too (Roundcube is a verified archive, not a
    // package: only its requirements are checked).
    const previewSteps: InstallStep[] = [
        ...together.map((id) => ({ id })),
        ...(service.id === 'roundcube' ? [] : [{
            id: service.id,
            ...(selectedPkg ? { package: selectedPkg } : {}),
            ...(phpChosen && phpTool ? { phpVersion: phpChosen } : {}),
        }]),
    ];
    const previewURL = plan ? installPreviewURL(previewSteps) : null;
    const preview = useRemote(previewURL, decodeInstallPreview);
    const [acknowledgedFor, setAcknowledgedFor] = useState<string | null>(null);
    const ackKey = installPreviewAckKey(previewURL, preview);
    const previewGate = installPreviewGate(previewURL ? preview : null, ackKey !== null && acknowledgedFor === ackKey);


    return (
        <>
            <Dialog
                id="service-install"
                icon={componentIcon(service.id, service.category)}
                title={t('services.installTitle', { name: componentName(service, t) })}
                description={componentDescription(service, t)}
                busy={busy || repoBusy}
                onDismiss={onCancel}
                actions={
                    <>
                        <Button variant="secondary" onClick={onCancel} disabled={busy || repoBusy}>{t('common.cancel')}</Button>
                        <Button
                            variant="primary"
                            onClick={() => onConfirm(selectedPkg || undefined, previewGate.confirmed, together, phpVersions.length > 0 ? phpChosen : '')}
                            disabled={busy || repoBusy || !repoKnown || !plan || plan.blocked || previewGate.hold || Boolean(repo?.required && (repo.error_code || !repo.enabled))}
                            icon={DownloadCloud}
                        >
                            {busy ? t('services.installing') : t('services.install')}
                        </Button>
                    </>
                }
            >
                <InstallRequirements
                    name={componentName(service, t)}
                    handle={planRead}
                    components={services.map((item) => ({ id: item.id, name: componentName(item, t), versions: item.versions }))}
                    roleName={(token) => (REQ_ROLE_KEYS[token] ? t(REQ_ROLE_KEYS[token] as TranslationKey) : null)}
                    phpVersions={phpVersions}
                    phpVersion={phpChosen}
                    phpDefault={phpDefault}
                    onPHPVersion={setPHPPicked}
                    busy={busy || repoBusy}
                />
                <div className="mb-4 rounded-lg border border-border bg-surface-2/50 p-3">
                    <div className="mb-2 flex items-center justify-between">
                        <span className="text-xs font-medium text-fg-subtle">{t('services.versionToInstall')}</span>
                        {/* A version is a literal and keeps the mono face; "could
                            not be checked" and "distribution default" are words.
                            Sürüm bir değerdir ve tek aralıklı yazılır; "kontrol
                            edilemedi" ve "dağıtım varsayılanı" sözcüktür. */}
                        {selectedPkg || candidate.remote.state === 'loading' || version ? (
                            <span className="font-mono text-sm font-semibold text-fg">
                                {selectedPkg || (candidate.remote.state === 'loading' ? '…' : version)}
                            </span>
                        ) : (
                            <span className="text-sm font-semibold text-fg">
                                {t(candidate.remote.state === 'known' ? 'services.versionDefault' : 'services.versionUnknown')}
                            </span>
                        )}
                    </div>
                    {/* alpha.124: no package names here; what the component
                        needs is said at component level above. */}
                    {service.id === 'php-fpm' && (
                        <p className="mt-2 text-xs text-fg-subtle">{t('services.phpVersionNote')}</p>
                    )}
                    {previewURL && (
                        <InstallPreviewNotes
                            repo={repo?.id}
                            handle={preview}
                            acknowledged={ackKey !== null && acknowledgedFor === ackKey}
                            onAcknowledge={(value) => setAcknowledgedFor(value ? ackKey : null)}
                            componentLabel={(id) => componentName(id, t)}
                            avoidable={Boolean(selectedPkg)}
                            selected={selectedPkg ? `${componentName(service, t)} ${versionOfPackage(selectedPkg)}` : componentName(service, t)}
                            recommended={version ? shortCandidate(version) : undefined}
                        />
                    )}
                </div>

                {repoRead.remote.state === 'loading' && <Checking label={t('services.repo.checking')} className="mb-4" />}
                {repoRead.remote.state === 'unknown' && (
                    <CouldNotCheck
                        className="mb-4"
                        text={t(repoObserved ? 'services.repo.stale' : 'services.repo.unknown', { name: componentName(service, t) })}
                        onRetry={() => void repoRead.retry()}
                        busy={repoRead.reading}
                    />
                )}
                {repo && (
                    <div className="mb-4 rounded-lg border border-border bg-surface-2/50 p-3">
                        <div className="mb-2 flex items-start gap-2">
                            <Layers className="mt-0.5 h-4 w-4 shrink-0 text-fg-subtle" />
                            <div className="min-w-0">
                                <p className="text-sm font-medium text-fg">{repo.name}</p>
                                <p className="text-xs text-fg-subtle">{repo.detail}</p>
                            </div>
                        </div>

                        {!repo.enabled ? (
                            <>
                                {/* Required repo (Netdata on Debian/Ubuntu): the
                                    package exists NOWHERE else, so pressing Install
                                    without it fails inside apt with "no installation
                                    candidate" — the operator's failed attempt on
                                    25 Jul. Say it up front instead.
                                    Zorunlu depo (Debian/Ubuntu'da Netdata): paket
                                    BAŞKA HİÇBİR yerde yok; onsuz Kur'a basmak apt
                                    içinde "kurulum adayı yok" ile düşer — operatörün
                                    25 Tem'deki başarısız denemesi. Bunu baştan söyle. */}
                                <p className={`mb-2 text-xs ${repo.required ? 'text-warning' : 'text-fg-subtle'}`}>
                                    {repo.required ? t('services.repo.requiredNote') : t('services.repo.note')}
                                </p>
                                {repoError && <p className="mb-2 text-xs text-danger">{repoError}</p>}
                                <Button
                                    variant="secondary"
                                    onClick={() => setRepoAction('enable')}
                                    disabled={repoBusy || busy || !repoKnown || Boolean(repo.error_code && !repo.repairable)}
                                    loading={repoBusy}
                                    icon={Layers}
                                >
                                    {repoBusy ? t('services.repo.enabling') : t('services.repo.enable')}
                                </Button>
                            </>
                        ) : (
                            <>
                                {repoError && <p className="mb-2 text-xs text-danger">{repoError}</p>}
                                <p className="mb-1.5 text-xs font-medium text-fg-subtle">{t('services.repo.chooseVersion')}</p>
                                <div className="flex flex-wrap gap-1.5">
                                    <button
                                        onClick={() => setSelectedPkg('')}
                                        disabled={repoBusy || busy}
                                        className={`rounded-md px-2.5 py-1 text-xs font-medium transition-colors ${
                                            selectedPkg === ''
                                                ? 'bg-primary text-primary-fg'
                                                : 'bg-surface-3 text-fg-muted hover:text-fg'
                                        } disabled:cursor-not-allowed disabled:opacity-50`}
                                    >
                                        {t('services.repo.distroDefault')}
                                        {version ? ` (${version})` : ''}
                                    </button>
                                    {(repo.packages || []).map((pkg) => (
                                        <button
                                            key={pkg}
                                            onClick={() => setSelectedPkg(pkg)}
                                            disabled={repoBusy || busy}
                                            className={`rounded-md px-2.5 py-1 font-mono text-xs font-medium transition-colors ${
                                                selectedPkg === pkg
                                                    ? 'bg-primary text-primary-fg'
                                                    : 'bg-surface-3 text-fg-muted hover:text-fg'
                                            } disabled:cursor-not-allowed disabled:opacity-50`}
                                        >
                                            {pkg}
                                        </button>
                                    ))}
                                </div>
                                <button
                                    onClick={() => setRepoAction('disable')}
                                    disabled={repoBusy || busy || !repoKnown}
                                    className="mt-2 text-xs text-fg-subtle underline decoration-dotted underline-offset-2 hover:text-fg disabled:opacity-40"
                                >
                                    {repoBusy ? '…' : t('services.repo.disable')}
                                </button>
                            </>
                        )}
                    </div>
                )}
            </Dialog>
            {repoAction === 'enable' && repo?.lane && (
                // alpha.108: a vendor lane is enabled only with its
                // confinement and automatic updates, shown first.
                <VendorLaneDialog
                    serviceId={service.id}
                    component={componentName(service, t)}
                    onClose={() => setRepoAction(null)}
                    onDone={() => {
                        setRepoAction(null);
                        void repoRead.retry();
                    }}
                />
            )}
            {repoAction && repo && !(repoAction === 'enable' && repo.lane) && (
                <RepositoryActionConfirmationDialog
                    action={repoAction}
                    repositoryName={repo.name || componentName(service, t)}
                    confirmDisabled={repoBusy ? true : busy}
                    onCancel={() => setRepoAction(null)}
                    onConfirm={() => {
                        const action = repoAction;
                        setRepoAction(null);
                        void toggleRepo(action);
                    }}
                />
            )}
        </>
    );
}

// The one outlined recipe of the row actions (alpha.94, critique item 6):
// Install, Manage, Versions and the DNS engine look alike, are 44 px tall on
// a phone, and say "unavailable" with a dashed outline, as Button does.
// Satır eylemlerinin tek çerçeveli tarifi.
const rowButtonClass = 'inline-flex items-center gap-1.5 rounded-lg border border-border-strong bg-surface px-2.5 py-1.5 text-xs font-medium text-fg transition-colors hover:bg-surface-2 disabled:cursor-not-allowed disabled:border-dashed disabled:bg-transparent disabled:text-fg-muted max-sm:min-h-11 max-sm:px-3';

// The version a row says (alpha.97, D-036): the multi-version runtimes their
// managed copies' versions; every other installed component the upstream part
// of its package version, in mono, with the full version as printed by the
// package database in its tooltip; "several versions" when its packages
// differ; nothing at all when it is not known.
// Satırın söylediği sürüm: runtime'lar kopyalarını, diğerleri paket sürümünün
// kısa biçimini (tam sürüm ipucunda), farklıysa "birden çok sürüm", bilinmiyorsa
// hiçbir şey.
const ROW_SUPPORT: Record<string, SupportComponent> = { 'php-fpm': 'php', postgresql: 'postgresql', mariadb: 'mariadb', node: 'node' };

// A component row says when one of its installed versions no longer
// receives security fixes, or soon will not (alpha.107, D-038 §5): the worst
// mark among its versions, from the dated support table.
// Bileşen satırı, kurulu sürümlerinden biri güvenlik düzeltmesi almıyorsa söyler.
function RowSupport({ service }: { service: ManagedService }) {
    const support = useSupportTable();
    const component = ROW_SUPPORT[service.id];
    if (!support || !component || !service.is_installed) return null;
    const rank = { unsupported: 0, ends_soon: 1, supported: 2, unknown: 3 } as const;
    let worst: { version: string; status: keyof typeof rank } | null = null;
    for (const version of service.versions) {
        const status = supportFor(support, component, version).status;
        if (!worst || rank[status] < rank[worst.status]) worst = { version, status };
    }
    if (!worst || (worst.status !== 'unsupported' && worst.status !== 'ends_soon')) return null;
    return <div className="mt-0.5"><SupportBadge table={support} component={component} version={worst.version} /></div>;
}

function RowVersion(props: { service: ManagedService; column?: boolean; className?: string; updateLocked?: boolean; updateLockedReason?: string }) {
    if (ROW_SUPPORT[props.service.id] && props.service.is_installed) {
        return (
            <>
                <RowVersionText {...props} />
                <RowSupport service={props.service} />
            </>
        );
    }
    // alpha.107: the webmail row also says an update is available (D-038 §9).
    // Once per row: the desktop version column (when drawn) shows the version
    // alone, so the Update button is never doubled.
    // Satır başına bir kez: sürüm sütunu yalnız sürümü gösterir.
    if (props.service.id === 'roundcube' && props.service.is_installed && !props.column) {
        return (
            <>
                <RoundcubeRowVersion {...props} />
                <RoundcubeRowUpdate locked={props.updateLocked === true} lockedReason={props.updateLockedReason ?? ''} />
            </>
        );
    }
    if (props.service.id === 'roundcube' && props.service.is_installed) return <RoundcubeRowVersion {...props} />;
    return <RowVersionText {...props} />;
}

// Roundcube is a tree, not a package, so the scan has no version for it. Its
// row says the version the installed tree says it is: the one the Agent reads
// for the update offer, from the same read as the row's update line.
// Roundcube paket değil ağaçtır; satır, güncelleme önerisinin okuduğu kurulu
// ağacın sürümünü, satırın güncelleme satırıyla aynı okumadan söyler.
const ROUNDCUBE_VERSION = /^[0-9]+\.[0-9]+(?:\.[0-9]+)?(?:-[a-z0-9]+)?$/;
function RoundcubeRowVersion({ service, column = false, className = '' }: { service: ManagedService; column?: boolean; className?: string }) {
    const handle = useRemote(ROUNDCUBE_UPDATE_URL, decodeRoundcubeUpdate, { freshFor: 10 * 60_000 });
    if (service.versions.length > 0 || packageVersionFacts(service) !== null) return <RowVersionText service={service} column={column} className={className} />;
    const version = handle.remote.state === 'known' && handle.remote.value.installed ? handle.remote.value.version ?? '' : '';
    if (!ROUNDCUBE_VERSION.test(version)) return null;
    return <div className={`truncate font-mono text-xs text-fg-muted ${className}`} title={version} data-row-version={version}>{version}</div>;
}

// The Roundcube row says an update is available (alpha.107); it shares the
// webmail page's read and says nothing until that read is known. Since
// alpha.108 it also carries the Update button: it opens the SAME confirmed
// flow as the webmail card on the Manage page (RoundcubeUpdateFlow.tsx), and
// the progress and the result are said here on the row. While mutations are
// locked the button is disabled and the reason is written beside it.
// Roundcube satırı, güncelleme varsa söyler ve Güncelle düğmesi taşır: Yönet
// sayfasındaki onaylı akışın AYNISINI açar; kilitliyken neden yazılıdır.
function RoundcubeRowUpdate({ locked, lockedReason }: { locked: boolean; lockedReason: string }) {
    const { t } = useI18n();
    const handle = useRemote(ROUNDCUBE_UPDATE_URL, decodeRoundcubeUpdate, { freshFor: 10 * 60_000 });
    const remote = handle.remote;
    const known = remote.state === 'known' ? remote.value : null;
    const latest = known?.latest_on_line ?? '';
    const flow = useRoundcubeUpdate({ current: known?.version, latest, lastUpdate: known?.last_update, onChanged: () => void handle.retry() });
    const offered = known !== null && known.update_available && latest !== '';
    const webmailUrl = known?.webmail_url ?? '';
    if (!offered && !flow.updating && !flow.result && webmailUrl === '') return null;
    const reason = lockedReason !== '' ? lockedReason : t('life.webmail.rowLocked');
    return (
        <div className="mt-1 space-y-1.5" data-row-webmail-update={latest}>
            <OpenWebmailLink url={webmailUrl} />
            {offered && (
                <div className="text-xs font-medium text-warning">
                    {t('life.webmail.rowAvailable', { latest })}
                </div>
            )}
            {offered && (
                <div className="relative">
                    <Button
                        variant="primary"
                        onClick={() => flow.setConfirming(true)}
                        disabled={locked || flow.updating}
                        aria-describedby={locked ? 'webmail-row-update-locked' : undefined}
                        className="max-sm:min-h-11"
                        data-row-webmail-update-button=""
                    >
                        {t('life.webmail.update', { latest })}
                    </Button>
                    {locked && (
                        <p id="webmail-row-update-locked" className="mt-1 text-pretty text-xs text-fg-muted" data-row-webmail-update-locked="">{reason}</p>
                    )}
                </div>
            )}
            <RoundcubeUpdateProgress updating={flow.updating} phase={flow.phase} result={flow.result} />
            {flow.confirming && (
                <RoundcubeUpdateDialog latest={latest} updating={flow.updating} onCancel={() => flow.setConfirming(false)} onConfirm={() => void flow.update()} />
            )}
        </div>
    );
}

function RowVersionText({ service, column = false, className = '' }: { service: ManagedService; column?: boolean; className?: string }) {
    const { t } = useI18n();
    if (!service.is_installed) return null;
    if (service.versions.length > 0) {
        return column && service.versions.length > 1 ? (
            <div className="flex flex-wrap gap-1" data-row-version="">
                {service.versions.map((version) => (
                    <span key={version} className="rounded bg-surface-2 px-1.5 py-0.5 font-mono text-xs text-fg-muted">{version}</span>
                ))}
            </div>
        ) : (
            // Never clipped silently (alpha.101): an ellipsis, and the whole
            // text in the tooltip. / Sessizce kırpılmaz: üç nokta ve ipucu.
            <div className={`truncate font-mono text-xs text-fg-muted ${className}`} title={service.versions.join(', ')} data-row-version="">{service.versions.join(', ')}</div>
        );
    }
    const facts = packageVersionFacts(service);
    if (!facts) return null;
    const source = t(facts.kept ? 'services.versionFromPackagesKept' : 'services.versionFromPackages');
    if (facts.several) {
        return (
            <div
                className={`text-xs text-fg-muted ${className}`}
                title={`${facts.packages.map((pkg) => `${pkg.package} ${pkg.version}`).join(', ')} · ${source}`}
                data-row-version="several"
            >
                {t('services.versionSeveral')}
            </div>
        );
    }
    return (
        <div
            className={`truncate font-mono text-xs text-fg-muted ${className}`}
            title={`${facts.full} · ${source}`}
            data-row-version={facts.full}
        >
            {facts.short}
            {/* Only the version is read out; where it came from stays in the tooltip. */}
            <span className="sr-only">{` (${facts.full})`}</span>
        </div>
    );
}

function RowIcon({ id, category, installed }: { id: string; category: string; installed: boolean }) {
    const Icon = componentIcon(id, category);
    return (
        <span className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-lg ${installed ? 'bg-surface-2 text-fg-muted' : 'bg-surface-subtle text-fg-subtle'}`} aria-hidden="true">
            <Icon className="h-4 w-4" />
        </span>
    );
}

function ActionIcon({
    children,
    title,
    onClick,
    disabled,
    tone,
}: {
    children: React.ReactNode;
    title: string;
    onClick: () => void;
    disabled?: boolean;
    tone: 'success' | 'danger' | 'warning';
}) {
    // Neutral at rest, its tone only under the pointer or the keyboard focus
    // (alpha.94, critique item 1): a healthy server no longer reads as a list
    // of faults, and amber never stands beside red on a running row
    // (DESIGN.md, State Colour and No-Adjacency rules). Stop's red stays in
    // its confirmation dialogue. On a phone the name is written and the
    // target is 44 px tall.
    // Dururken nötr; ton yalnız işaretçi ya da klavye odağında. Telefonda ad
    // yazılır ve hedef 44 piksel yüksekliğindedir.
    // Restart, Stop, Repair, Start and Delete share this one shape (alpha.95,
    // owner's screens: restart and stop were borderless beside a bordered
    // delete): the same size, the same outline, neutral at rest.
    // Yeniden başlat, Durdur, Onar, Başlat ve Sil aynı biçimi paylaşır.
    const toneCls = {
        success: 'hover:bg-success/10 hover:text-success focus-visible:text-success',
        danger: 'hover:bg-danger/10 hover:text-danger focus-visible:text-danger',
        warning: 'hover:bg-warning-mark/20 hover:text-warning focus-visible:text-warning',
    }[tone];
    return (
        <button
            type="button"
            title={title}
            aria-label={title}
            onClick={onClick}
            disabled={disabled}
            className={`inline-flex items-center gap-1.5 rounded-lg border border-border-strong bg-surface p-1.5 text-xs font-medium text-fg-muted transition-colors disabled:cursor-not-allowed disabled:border-dashed disabled:bg-transparent disabled:text-fg-subtle disabled:hover:bg-transparent max-sm:min-h-11 max-sm:px-3 ${toneCls}`}
        >
            {children}
            <span className="sm:sr-only">{title}</span>
        </button>
    );
}


// Local until B4 unifies the 5+ copies across the app. / B4 uygulamadaki 5+
// kopyayı tekleştirene dek yerel.
function fmtBytes(n: number): string {
    if (n >= 1024 * 1024 * 1024) return `${(n / (1024 * 1024 * 1024)).toFixed(1)} GB`;
    if (n >= 1024 * 1024) return `${Math.round(n / (1024 * 1024))} MB`;
    return `${Math.max(1, Math.round(n / 1024))} KB`;
}

// The version drawer (B3b): a runtime's versions live INSIDE the row, one
// sub-row per installed copy — status and start/stop per unit-bearing copy
// (php8.3-fpm), size for tarball trees (node), an honest "system" badge for
// what the panel found but did not install. For a tarball runtime this is
// also the ONLY place a version is installed from — versions never multiply
// the main list (D-010), and the package dialog stays a package dialog.
//
// Sürüm çekmecesi (B3b): runtime'ın sürümleri satırın İÇİNDE yaşar, kurulu
// kopya başına bir alt satır — unit taşıyan kopyada (php8.3-fpm) durum ve
// başlat/durdur, tarball ağacında (node) boyut, panelin bulduğu ama kurmadığı
// için dürüst "sistem" rozeti. Tarball runtime için sürüm kurmanın TEK adresi
// de burasıdır — sürümler ana listeyi asla çoğaltmaz (D-010) ve paket modalı
// paket modalı olarak kalır.
function VersionDrawer({
    service,
    busy,
    mutationDisabled,
    onInstanceAction,
    onVersionInstalled,
    onStateUnverified,
    onInstallPackage,
    onInstallNode,
    removeRequest,
    onRemoveRequestTaken,
    onRemoveComponent,
    onRemoveWhole,
}: {
    service: ManagedService;
    busy: string | null;
    mutationDisabled: boolean;
    onInstanceAction: (serviceId: string, unit: string, action: 'start' | 'stop' | 'restart') => void;
    onVersionInstalled: () => Promise<boolean>;
    onStateUnverified: (error: ApiError) => void;
    onInstallPackage: (pkg: string, version: string) => Promise<boolean>;
    onInstallNode: (version: string) => Promise<boolean>;
    /** A version the row's remove button chose (alpha.106): its removal opens here. */
    removeRequest?: { version: string; token: number } | null;
    onRemoveRequestTaken?: () => void;
    /** Opens another component's removal, named as a next action. */
    onRemoveComponent?: (id: string) => void;
    /** Opens the whole component's removal, every version. */
    onRemoveWhole?: () => void;
}) {
    const { t } = useI18n();
    const instances = service.instances ?? [];
    const tarball = isTarballRuntime(service);
    const blocked = (service.requires_missing?.length ?? 0) > 0;
    const nodeInstallHere = tarball && service.id === 'node' && !blocked;
    const [installing, setInstalling] = useState<string | null>(null);

    // Package-repo runtimes (php-fpm via Sury): installing an ADDITIONAL
    // version happens here too — before this, the version-pick dialog only
    // appeared while the service was NOT installed, so with 8.4 on the
    // machine there was no panel path to add 7.4 for a legacy site (caught
    // by the operator, 23 Jul). Same single-address rule as node: install
    // and remove live in the drawer.
    // Paket-depolu runtime'lar (Sury'li php-fpm): EK sürüm kurmak da burada —
    // bundan önce sürüm seçtiren pencere yalnız servis KURULU DEĞİLKEN
    // çıkıyordu; makinede 8.4 varken eski bir site için 7.4 eklemenin
    // panelden yolu yoktu (operatör yakaladı, 23 Tem). Node'la aynı
    // tek-adres kuralı: kur da kaldır da çekmecede.
    const [repo, setRepo] = useState<RepoInfo | null>(null);
    const [repoBusy, setRepoBusy] = useState(false);
    const repoError = repo?.error_code ? apiErrorText({ message: '', code: repo.error_code }, t, 'services.actionFailed') : '';
    const [repoAction, setRepoAction] = useState<'enable' | null>(null);
    const [repoToken, setRepoToken] = useState(0);
    useEffect(() => {
        if (tarball || service.kind !== 'runtime') return;
        fetch(`/api/v1/repo?service_id=${encodeURIComponent(service.id)}`)
            .then((r) => (r.ok ? r.json() : null))
            .then((d: RepoInfo | null) => setRepo(d && d.available ? d : null))
            .catch(() => {});
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [service.id, repoToken]);

    const enableRepo = async () => {
        setRepoBusy(true);
        try {
            const res = await fetch('/api/v1/repo', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ service_id: service.id, action: 'enable' }),
            });
            if (!res.ok) {
                showToast('error', apiErrorText(await readApiError(res), t, 'services.actionFailed'));
                return;
            }
            const d: RepoInfo = await res.json();
            setRepo(d);
        } catch {
            showToast('error', t('services.actionFailed'));
        } finally {
            setRepoBusy(false);
        }
    };

    const installPackage = async (pkg: string, version: string) => {
        if (installing) return;
        if (!(await confirmUnsupportedInstall(version))) return;
        setInstalling(pkg);
        try {
            await onInstallPackage(pkg, version);
        } finally {
            setInstalling(null);
        }
    };

    // "php8.2-fpm" → "8.2". / "php8.2-fpm" → "8.2".
    const pkgVersion = (pkg: string) => /([0-9]+\.[0-9]+)/.exec(pkg)?.[1] ?? '';
    // alpha.107 (D-038 §11): each version is marked from the dated support
    // table (the server's answer: the distribution that ships it or its
    // upstream, with the date), never from a hard-coded threshold; a
    // version the table does not know is "not known". Installing one that
    // no longer receives security fixes asks first.
    // Her sürüm tarihli destek tablosundan işaretlenir; sabit eşik yok.
    const support = useSupportTable();
    const supportComponent: SupportComponent | null = service.id === 'php-fpm' ? 'php' : service.id === 'node' ? 'node' : service.id === 'postgresql' ? 'postgresql' : service.id === 'mariadb' ? 'mariadb' : null;
    const { locale } = useI18n();
    const isEOL = (version: string) => supportComponent !== null && supportFor(support, supportComponent, version).status === 'unsupported';
    const confirmUnsupportedInstall = async (version: string) => {
        if (!supportComponent) return true;
        const question = supportConfirmation(t, locale, support, supportComponent, version, 'install');
        return !question || confirmAction({ message: question });
    };

    // Named LTS options from the official index — the free-text semver box
    // died with B3d: an operator picks "Node 24 (LTS)" the way they pick
    // "PHP 8.3", they do not transcribe version numbers.
    // Resmi dizinden adlandırılmış LTS seçenekleri — serbest semver kutusu
    // B3d ile öldü: operatör "PHP 8.3" seçer gibi "Node 24 (LTS)" seçer,
    // sürüm numarası kopyalamaz.
    const [lts, setLts] = useState<{ version: string; name: string }[] | null>(null);
    const [ltsFailed, setLtsFailed] = useState(false);
    const loadLts = () => {
        setLtsFailed(false);
        setLts(null);
        fetch('/api/v1/runtimes/node/lts')
            .then((r) => (r.ok ? r.json() : Promise.reject()))
            .then((d) => setLts(d?.releases ?? []))
            .catch(() => setLtsFailed(true));
    };
    useEffect(() => {
        if (nodeInstallHere) loadLts();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [nodeInstallHere]);

    const installVersion = async (version: string) => {
        if (installing) return;
        if (!(await confirmUnsupportedInstall(version))) return;
        setInstalling(version);
        try {
            await onInstallNode(version);
        } finally {
            setInstalling(null);
        }
    };

    // Per-version removal (B3d) — the reason the drawer may offer delete at
    // all: the panel refuses with the blocking-site list while anything runs
    // on the version, and that refusal renders right here in the confirm
    // dialog. php versions go through the package pick; node versions
    // through their own endpoint. Unmanaged ("system") rows never get one.
    // Sürüm başına kaldırma (B3d) — çekmecenin silme sunabilmesinin sebebi:
    // sürümün üstünde bir şey koşarken panel, engelleyen-site listesiyle
    // reddeder ve o ret tam burada, onay penceresinde çizilir. php sürümleri
    // paket seçiminden, node sürümleri kendi ucundan gider. Yönetilmeyen
    // ("sistem") satıra silme verilmez.
    const [removeTarget, setRemoveTarget] = useState<ServiceInstance | null>(null);
    const [removeError, setRemoveError] = useState<ApiError | null>(null);
    const [removing, setRemoving] = useState(false);
    // alpha.104: who uses each PHP version (sites, webmail, phpMyAdmin,
    // phpPgAdmin), read once when the list opens and after a change; the
    // removal dialog reads what the removal would take, and offers to move the
    // tools first.
    // Her PHP sürümünü kimin kullandığı; kaldırma penceresi araçları önce taşımayı sunar.
    const phpVersions = service.id === 'php-fpm' && service.is_installed === true;
    const [phpTools, setPhpTools] = useState<PHPToolsInfo | null>(null);
    const [phpToolsToken, setPhpToolsToken] = useState(0);
    const instanceVersions = instances.map((inst) => inst.version).join(',');
    useEffect(() => {
        if (!phpVersions) return;
        const controller = typeof AbortController === 'undefined' ? null : new AbortController();
        void readPHPTools(controller?.signal).then((info) => { if (!controller?.signal.aborted) setPhpTools(info); });
        return () => controller?.abort();
    }, [phpVersions, instanceVersions, phpToolsToken]);
    // alpha.123 (D-045): a Node.js version's removal reads what runs on it too.
    const nodeVersions = service.id === 'node';
    const versionImpact = useRemovalImpact(service.id, (Boolean(removeTarget?.unit) && phpVersions) || (Boolean(removeTarget) && nodeVersions),
        nodeVersions ? '' : removeTarget?.unit ?? '', nodeVersions ? removeTarget?.version ?? '' : '');
    const [moveTo, setMoveTo] = useState('');
    const [moveFailure, setMoveFailure] = useState<PHPToolMoveFailure | null>(null);
    const toolName = (tool: string) => componentName({ id: PHP_TOOL_SERVICE_ID[tool as keyof typeof PHP_TOOL_SERVICE_ID] ?? tool, name: tool }, t);
    const removeVersion = async (inst: ServiceInstance, moveToolsTo = '') => {
        setRemoving(true);
        setRemoveError(null);
        setMoveFailure(null);
        try {
            const res = inst.unit
                ? await fetch('/api/v1/service/uninstall', {
                      method: 'POST',
                      headers: { 'Content-Type': 'application/json' },
                      body: JSON.stringify({ service_id: service.id, package: inst.unit, ...(moveToolsTo ? { move_tools_to: moveToolsTo } : {}) }),
                  })
                : await fetch(`/api/v1/runtimes/node/${inst.version}`, { method: 'DELETE' });
            if (!res.ok) {
                const raw = await answerBody(res);
                const error = await readApiError(res);
                // A move that did not complete: say what moved, what was put
                // back and that the version stays (alpha.104).
                // Tamamlanmayan taşıma: neyin taşındığını, neyin geri konduğunu söyle.
                if (error.code === 'PHP_TOOL_MOVE_FAILED') {
                    setMoveFailure(decodePHPToolMoveFailure(raw));
                    setPhpToolsToken((n) => n + 1);
                    versionImpact.retry();
                    await onVersionInstalled();
                    return;
                }
                // The tools moved, then the removal was refused or its answer
                // was lost (alpha.104 review): say what moved, then the
                // refusal, and read everything again.
                // Araçlar taşındı, sonra kaldırma reddedildi ya da yanıtı kayboldu.
                const afterMoves = decodePHPToolMoveFailure(raw);
                if (afterMoves && afterMoves.moved.length > 0) {
                    const movedTo = typeof (raw as { moved_to?: unknown } | null)?.moved_to === 'string' ? String((raw as { moved_to: string }).moved_to) : moveToolsTo;
                    setMoveFailure({ ...afterMoves, tool: '', version: afterMoves.version || movedTo, error: '' });
                    // After moves the refusal never says "Nothing was removed":
                    // the tools moved. Its after-moves wording leads with the version.
                    // Taşımalardan sonra ret "Hiçbir şey kaldırılmadı" demez.
                    setRemoveError(error.code === 'REMOVAL_UNKNOWN_AFTER_MOVES' ? null : { ...error, code: 'afterMoves.' + (AFTER_MOVES_CODES.has(error.code ?? '') ? error.code : 'REMOVAL_REFUSED') });
                    setPhpToolsToken((n) => n + 1);
                    versionImpact.retry();
                    await onVersionInstalled();
                    return;
                }
                if (error.code === 'SERVICE_STATE_REFRESH_FAILED') {
                    setRemoveTarget(null);
                    onStateUnverified(error);
                    return;
                }
                // These responses carry a verified post-mutation snapshot.
                // Warn, close the stale modal and reload instead of pretending
                // the original row is still authoritative.
                // Bu yanıtlar değişiklik sonrası doğrulanmış snapshot taşır.
                // Eski satırı yetkili sanmak yerine uyar, modalı kapat ve yeniden yükle.
                if (
                    error.code === 'FIREWALL_SYNC_FAILED' ||
                    error.code === 'MAIL_FILTER_SYNC_FAILED' ||
                    error.code === 'SERVICE_UNINSTALL_PARTIAL'
                ) {
                    setRemoveTarget(null);
                    showToast('error', apiErrorText(error, t, 'services.actionFailed'));
                    await onVersionInstalled();
                    return;
                }
                setRemoveError(error);
                return;
            }
            setRemoveTarget(null);
            const done = await answerBody(res) as { moved?: unknown; moved_to?: unknown } | null;
            const moved = Array.isArray(done?.moved) ? (done?.moved as unknown[]).filter((tool): tool is string => typeof tool === 'string') : [];
            showToast('success', moved.length > 0
                ? t('services.version.movedAndRemoved', { tools: moved.map(toolName).join(', '), target: String(done?.moved_to ?? moveToolsTo), version: inst.version })
                : t('services.versionRemoved', { version: inst.version }));
            setPhpToolsToken((n) => n + 1);
            // The endpoint mutation is not enough to trust the old row. Wait
            // for the parent scan and keep its safety lock when verification
            // fails.
            // Uç nokta mutasyonu eski satıra güvenmek için yeterli değildir.
            // Üst bileşenin taramasını bekle; doğrulama başarısızsa güvenlik
            // kilidini koru.
            if (!(await onVersionInstalled())) return;
        } catch {
            onStateUnverified({ message: t('services.actionFailed') });
        } finally {
            setRemoving(false);
        }
    };
    const canRemove = (inst: ServiceInstance) =>
        inst.managed && (inst.unit ? service.kind === 'runtime' : service.id === 'node');
    // The row's "which version?" answer continues into this version's own
    // removal, with its move-then-remove (alpha.106).
    // Satırdaki "hangi sürüm?" yanıtı bu sürümün kendi kaldırmasına geçer.
    useEffect(() => {
        if (!removeRequest) return;
        const inst = instances.find((candidate) => candidate.version === removeRequest.version && canRemove(candidate));
        onRemoveRequestTaken?.();
        if (!inst) return;
        setRemoveError(null);
        setMoveFailure(null);
        setRemoveTarget(inst);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [removeRequest?.token]);

    return (
        <fieldset
            disabled={mutationDisabled}
            aria-busy={mutationDisabled}
            className="relative mt-1 w-full rounded-lg border border-border bg-surface-2/40 px-4 py-3"
        >
            <div className="mb-1 text-xs font-semibold uppercase tracking-wide text-fg-subtle">
                {t('services.instancesTitle')}
            </div>
            {instances.length === 0 ? (
                <div className="py-1 text-sm text-fg-subtle">{t('services.instancesEmpty')}</div>
            ) : (
                <ul className="divide-y divide-border/60">
                    {instances.map((inst) => {
                        const instRunning = isServiceRunning(inst.status);
                        const instBusy = busy === `${service.id}:${inst.unit}`;
                        return (
                            <li key={`${inst.version}:${inst.unit ?? inst.path ?? ''}`} className="flex flex-wrap items-center gap-x-4 gap-y-1 py-2">
                                <span className="w-16 shrink-0 font-mono text-sm font-medium text-fg">{inst.version || '—'}</span>
                                {supportComponent && inst.version && <SupportBadge table={support} component={supportComponent} version={inst.version} />}
                                {phpVersions && phpTools && <VersionUsage info={phpTools} version={inst.version} toolName={toolName} />}
                                {!inst.managed && (
                                    <span
                                        title={t('services.systemRuntimeHint')}
                                        className="rounded bg-surface-2 px-1.5 py-0.5 text-xs font-semibold uppercase tracking-wide text-fg-subtle"
                                    >
                                        {t('services.systemRuntime')}
                                    </span>
                                )}
                                {inst.unit ? (
                                    <span className="inline-flex w-28 items-center gap-1.5 text-sm text-fg-muted">
                                        <StatusDot tone={instRunning ? 'success' : 'danger'} />
                                        {instRunning ? t('services.running') : t('services.stopped')}
                                    </span>
                                ) : (
                                    /* No unit → nothing to run; "installed" is the whole
                                       truth. / Unit yok → koşacak şey yok; "kurulu" tam
                                       gerçektir. */
                                    <span className="w-28 text-sm text-fg-subtle">{t('services.installedLabel')}</span>
                                )}
                                {inst.unit && <span className="hidden font-mono text-xs text-fg-subtle md:inline">{inst.unit}</span>}
                                {(inst.size_bytes ?? 0) > 0 && (
                                    <span className="text-xs text-fg-subtle">{fmtBytes(inst.size_bytes as number)}</span>
                                )}
                                {/* alpha.108: installed from a vendor repository that was
                                    disabled since; nothing updates it any more. */}
                                {repo && (repo.no_longer_updated ?? []).includes(`php${inst.version}-fpm`) && (
                                    <span
                                        title={t('lane.noLongerHint', { repo: repo.name ?? '', date: lifeDate(repo.disabled_at, locale) })}
                                        className="rounded bg-warning/15 px-1.5 py-0.5 text-xs font-semibold text-warning"
                                        data-no-longer-updated={inst.version}
                                    >
                                        {t('lane.noLonger')}
                                    </span>
                                )}
                                {supportComponent && inst.version && (() => {
                                    const mark = testedMark(support, supportComponent, inst.version);
                                    return mark ? <TestedMark mark={mark} os={support?.distro_name ?? ''} /> : null;
                                })()}
                                {(inst.unit && inst.managed) || canRemove(inst) ? (
                                    <span className="ml-auto flex items-center gap-1">
                                        {inst.unit && inst.managed && (instRunning ? (
                                            <>
                                                <ActionIcon
                                                    title={t('services.restart')}
                                                    onClick={() => onInstanceAction(service.id, inst.unit as string, 'restart')}
                                                    disabled={instBusy}
                                                    tone="warning"
                                                >
                                                    <RotateCw className="h-4 w-4" />
                                                </ActionIcon>
                                                <ActionIcon
                                                    title={t('services.stop')}
                                                    onClick={() => onInstanceAction(service.id, inst.unit as string, 'stop')}
                                                    disabled={instBusy}
                                                    tone="danger"
                                                >
                                                    <StopCircle className="h-4 w-4" aria-hidden="true" />
                                                </ActionIcon>
                                            </>
                                        ) : (
                                            <ActionIcon
                                                title={t('services.start')}
                                                onClick={() => onInstanceAction(service.id, inst.unit as string, 'start')}
                                                disabled={instBusy}
                                                tone="success"
                                            >
                                                <Play className="h-4 w-4" aria-hidden="true" />
                                            </ActionIcon>
                                        ))}
                                        {canRemove(inst) && (
                                            <ActionIcon
                                                title={t('services.removeVersion')}
                                                onClick={() => { setRemoveError(null); setMoveFailure(null); setRemoveTarget(inst); }}
                                                disabled={removing}
                                                tone="danger"
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </ActionIcon>
                                        )}
                                    </span>
                                ) : null}
                            </li>
                        );
                    })}
                </ul>
            )}
            {/* Additional versions for a repo-backed runtime (php via Sury).
                Not-yet-installed lines render as install buttons; EOL lines
                are labeled, never hidden — a legacy site is a legitimate
                reason, an unlabeled trap is not.
                Depo-destekli runtime'da ek sürümler (Sury'li php). Kurulu
                olmayan hatlar kurulum düğmesi olur; EOL hatlar etiketlenir,
                asla gizlenmez — eski site meşru sebeptir, etiketsiz tuzak
                değildir. */}
            {!tarball && repo && (
                <div className="mt-2 border-t border-border/60 pt-3">
                    {!repo.enabled ? (
                        <>
                            {/* alpha.108 (D-038 amendment "two lanes"): the default
                                lane is the operating system's packages; the versions
                                only the vendor ships are named, locked, with who
                                patches them. */}
                            {repo.lane && <LockedVendorVersions service={service} repoName={repo.name ?? ''} installed={instances.map((inst) => inst.version)} />}
                            <div className="mt-2 flex flex-wrap items-center gap-3">
                                <span className={`text-xs ${repoError ? 'text-danger' : 'text-fg-subtle'}`}>
                                    {repoError || t('services.repo.note')}
                                </span>
                                <Button variant="secondary" onClick={() => setRepoAction('enable')} disabled={repoBusy || Boolean(repo.error_code && !repo.repairable)} loading={repoBusy}>
                                    {repoBusy ? t('services.repo.enabling') : repo.lane ? t('lane.locked.enable', { repo: LANE_FOR_COMPONENT[service.id]?.name ?? repo.name ?? '' }) : t('services.repo.enable')}
                                </Button>
                            </div>
                        </>
                    ) : (
                        <>
                            <div className="flex flex-wrap items-center gap-2">
                                {(repo.packages ?? []).map((pkg) => {
                                    const v = pkgVersion(pkg);
                                    const already = instances.some((i) => i.managed && i.version === v);
                                    if (!v || already) return null;
                                    return (
                                        <button
                                            key={pkg}
                                            onClick={() => installPackage(pkg, v)}
                                            disabled={installing !== null}
                                            title={isEOL(v) ? t('services.eolHint') : pkg}
                                            className="inline-flex items-center gap-1.5 rounded-lg border border-border-strong bg-surface px-3 py-1.5 text-xs font-semibold text-fg transition-colors hover:bg-surface-2 disabled:opacity-50"
                                        >
                                            <DownloadCloud className="h-3.5 w-3.5" />
                                            {installing === pkg ? t('services.installing') : `${componentName(service, t)} ${v}`}
                                            {isEOL(v) && (
                                                <span className="rounded bg-warning/15 px-1 py-0.5 text-xs font-bold uppercase text-warning">
                                                    {t('services.eolBadge')}
                                                </span>
                                            )}
                                            {supportComponent && (() => {
                                                const mark = testedMark(support, supportComponent, v);
                                                return mark ? <TestedMark mark={mark} os={support?.distro_name ?? ''} /> : null;
                                            })()}
                                        </button>
                                    );
                                })}
                            </div>
                            <div className="mt-1.5 text-xs text-fg-subtle">{t('services.phpVersionsHint')}</div>
                        </>
                    )}
                </div>
            )}
            {/* The install endpoint is node-specific today; when a second
                tarball runtime arrives the endpoint generalizes and this id
                check dissolves into it. Posting python versions to the node
                endpoint is the bug this line prevents.
                Kurulum ucu bugün node'a özgü; ikinci bir tarball runtime
                gelince uç genelleşir ve bu id denetimi onun içinde erir.
                Node ucuna python sürümü göndermek, bu satırın önlediği hatadır. */}
            {tarball && service.id === 'node' && (
                <div className="mt-2 border-t border-border/60 pt-3">
                    {blocked ? (
                        /* The same declarative gate as the row's Install button:
                           requirements first. / Satırdaki Kur ile aynı bildirimsel
                           kapı: önce gereksinimler. */
                        <div className="text-sm text-fg-subtle">
                            {t('services.requiresLabel', {
                                names: (service.requires_missing ?? [])
                                    .map((tok) => (REQ_ROLE_KEYS[tok] ? t(REQ_ROLE_KEYS[tok] as Parameters<typeof t>[0]) : tok))
                                    .join(', '),
                            })}
                        </div>
                    ) : (
                        <>
                            {lts === null && !ltsFailed && (
                                <div className="text-sm text-fg-subtle">{t('services.ltsLoading')}</div>
                            )}
                            {ltsFailed && (
                                <div className="flex flex-wrap items-center gap-3 text-sm text-fg-subtle">
                                    {t('services.ltsFailed')}
                                    <Button variant="secondary" onClick={loadLts}>{t('services.ltsRetry')}</Button>
                                </div>
                            )}
                            {lts !== null && (
                                <div className="flex flex-wrap items-center gap-2">
                                    {lts.map((rel) => {
                                        const already = instances.some((i) => i.managed && i.version === rel.version);
                                        const major = rel.version.split('.')[0];
                                        return (
                                            <button
                                                key={rel.version}
                                                onClick={() => installVersion(rel.version)}
                                                disabled={already || installing !== null}
                                                className="inline-flex items-center gap-1.5 rounded-lg border border-border-strong bg-surface px-3 py-1.5 text-xs font-semibold text-fg transition-colors hover:bg-surface-2 disabled:opacity-50"
                                            >
                                                <DownloadCloud className="h-3.5 w-3.5" />
                                                {installing === rel.version
                                                    ? t('services.installing')
                                                    : already
                                                      ? t('services.ltsInstalled', { major })
                                                      : `Node ${major} LTS · ${rel.version}`}
                                            </button>
                                        );
                                    })}
                                </div>
                            )}
                            <div className="mt-1.5 text-xs text-fg-subtle">{t('services.nodeInstallHint')}</div>
                            {/* alpha.107 (D-038 §9): newer patches on the installed lines. */}
                            <NodePatches installed={instances.filter((i) => i.managed).map((i) => i.version)} onInstall={(version) => installVersion(version)} />
                            {/* alpha.127: Node.js sites in the site sandbox. */}
                            <NodeSandboxCard />
                        </>
                    )}
                </div>
            )}
            {repoAction && repo?.lane && (
                <VendorLaneDialog
                    serviceId={service.id}
                    component={componentName(service, t)}
                    onClose={() => setRepoAction(null)}
                    onDone={() => {
                        setRepoAction(null);
                        setRepoToken((n) => n + 1);
                    }}
                />
            )}
            {repoAction && repo && !repo.lane && (
                <RepositoryActionConfirmationDialog
                    action={repoAction}
                    repositoryName={repo.name || componentName(service, t)}
                    confirmDisabled={repoBusy}
                    onCancel={() => setRepoAction(null)}
                    onConfirm={() => {
                        setRepoAction(null);
                        void enableRepo();
                    }}
                />
            )}
                {/* No backdrop dismissal on a DESTRUCTIVE dialog. The operator
                    pressed Uninstall on BIND, clicked next to the box, and the
                    dialog vanished without a trace — which reads exactly like
                    "I said remove and it did not remove" (24 Jul; the audit log
                    later showed the request had never been sent). A silent
                    cancel is indistinguishable from a broken button, so leaving
                    requires the explicit Cancel. The install dialog keeps its
                    backdrop dismissal: dropping an install prompt costs nothing.
                    Yıkıcı diyalogda arka plana tıklayarak kapatma YOK. Operatör
                    BIND'de Kaldır'a bastı, kutunun yanına tıkladı ve diyalog iz
                    bırakmadan kayboldu — bu, "kaldır dedim kaldırmadı" diye
                    okunur (24 Tem; denetim kaydı isteğin hiç gönderilmediğini
                    sonradan gösterdi). Sessiz vazgeçme, bozuk düğmeden ayırt
                    edilemez; çıkmak için açıkça Vazgeç gerekir. Kurulum
                    diyalogu arka plan kapatmasını korur: kurulum istemini
                    düşürmenin bedeli yok. */}
            {removeTarget && (
                <Dialog
                    id="service-remove-version"
                    tone="danger"
                    icon={Trash2}
                    dismissible={false}
                    busy={removing}
                    title={t('services.removeVersionTitle', { name: componentName(service, t), version: removeTarget.version })}
                    actions={(() => {
                        const known = ((removeTarget.unit && phpVersions) || nodeVersions) && versionImpact.read.state === 'known' ? versionImpact.read.impact : null;
                        const sim = known?.simulation ?? null;
                        const sitesBlock = Boolean(known?.hosted?.blocks_removal) || removalPlanRefused(known?.plan ?? null);
                        const collateral = sim?.state === 'checked' && sim.collateral.length > 0;
                        const toolsBound = (sim?.bound_tools.length ?? 0) > 0;
                        const targets = otherVersions(phpTools, removeTarget.version);
                        const target = targets.includes(moveTo) ? moveTo : targets[0] ?? '';
                        // Offered only when the package manager answered and
                        // takes nothing else: otherwise the tools would move
                        // and the version stay (alpha.104 review).
                        // Yalnız paket yöneticisi yanıtladıysa ve başka bir şey almıyorsa.
                        const offerMove = toolsBound && sim?.state === 'checked' && !sitesBlock && !collateral && target !== '';
                        const refused = (Boolean(sim?.refuses) || sitesBlock) && !offerMove;
                        if (refused) return <RefusedActions onClose={() => setRemoveTarget(null)} busy={removing} />;
                        return (
                            <>
                                <Button variant="secondary" onClick={() => setRemoveTarget(null)} disabled={removing}>
                                    {t('common.cancel')}
                                </Button>
                                {offerMove ? (
                                    <Button variant="danger" onClick={() => removeVersion(removeTarget, target)} disabled={removing} loading={removing} icon={Trash2} data-version-move-remove="">
                                        {removing ? t('services.version.moving', { version: target }) : t('services.version.moveButton', { version: target })}
                                    </Button>
                                ) : (
                                    <Button variant="danger" onClick={() => removeVersion(removeTarget)} disabled={removing} loading={removing} icon={Trash2}>
                                        {removing ? t('services.uninstalling') : t('services.removeVersion')}
                                    </Button>
                                )}
                            </>
                        );
                    })()}
                >
                    {/* What a failed move did comes first, where it is seen.
                        Başarısız taşımanın yaptığı önce, görüldüğü yerde. */}
                    {moveFailure && <MoveFailureNote failure={moveFailure} removed={removeTarget.version} toolName={toolName} />}
                    {/* After moves, the refusal stands with them, where it is seen
                        on a phone too. / Taşımalardan sonra ret onların yanında. */}
                    {moveFailure && <ErrorBanner error={removeError} className="mb-3" />}
                    {((removeTarget.unit && phpVersions) || nodeVersions) && (
                        <VersionRemovalImpact
                            name={`${componentName(service, t)} ${removeTarget.version}`}
                            whole={componentName(service, t)}
                            serviceId={service.id}
                            version={removeTarget.version}
                            read={versionImpact.read}
                            onRetry={versionImpact.retry}
                            targets={otherVersions(phpTools, removeTarget.version)}
                            versions={phpTools === null ? 'checking' : phpTools.state === 'read' ? 'read' : 'unknown'}
                            onRetryVersions={() => setPhpToolsToken((n) => n + 1)}
                            moveTo={moveTo}
                            onMoveTo={setMoveTo}
                            moving={removing}
                            nameOf={(id) => componentName({ id, name: id }, t)}
                            onRemoveComponent={onRemoveComponent ? (id) => { setRemoveTarget(null); onRemoveComponent(id); } : undefined}
                            onRemoveWhole={onRemoveWhole ? () => { setRemoveTarget(null); onRemoveWhole(); } : undefined}
                        />
                    )}
                    {/* The refusal's evidence — the blocking sites — lands
                        here, in the confirm dialog (B3d).
                        Retin kanıtı — engelleyen siteler — buraya, onay
                        penceresine düşer (B3d). */}
                    {!moveFailure && <ErrorBanner error={removeError} />}
                </Dialog>
            )}
        </fieldset>
    );
}

// The default lane's locked versions (alpha.108, D-038 amendment "two
// lanes"): the maintained versions the dated support table says this server's
// distribution does not ship (their provider is the upstream, through the
// vendor repository). Named and locked, with who patches them; enabling the
// vendor lane is the administrator's informed choice.
// Varsayılan yolun kilitli sürümleri: dağıtımın getirmediği bakımdaki sürümler.
function LockedVendorVersions({ service, repoName, installed }: { service: ManagedService; repoName: string; installed: string[] }) {
    const { t } = useI18n();
    const support = useSupportTable();
    const component: SupportComponent | null = service.id === 'php-fpm' ? 'php' : service.id === 'postgresql' ? 'postgresql' : null;
    const lane = LANE_FOR_COMPONENT[service.id];
    if (!component || !support || !lane) return null;
    const versions = Object.entries(support.statuses?.[component] ?? {})
        .filter(([version, result]) => result.provider === 'upstream' && (result.status === 'supported' || result.status === 'ends_soon') && !installed.includes(version))
        .map(([version]) => version)
        .sort((a, b) => b.localeCompare(a, undefined, { numeric: true }));
    if (versions.length === 0) return null;
    const os = support.distro_name ?? '';
    return (
        <div data-locked-versions={versions.join(',')}>
            <p className="text-xs font-semibold text-fg-subtle">{t('lane.locked.title', { repo: lane.name || repoName })}</p>
            <div className="mt-1.5 flex flex-wrap items-center gap-2">
                {versions.map((version) => (
                    <span
                        key={version}
                        title={t('lane.locked.hint', { repo: lane.name || repoName })}
                        aria-disabled="true"
                        className="inline-flex items-center gap-1.5 rounded-lg border border-dashed border-border-strong px-3 py-1.5 text-xs font-semibold text-fg-muted"
                        data-locked-version={version}
                    >
                        <ShieldOff className="h-3.5 w-3.5" aria-hidden="true" />
                        {`${componentName(service, t)} ${version}`}
                    </span>
                ))}
            </div>
            <p className="mt-1.5 text-xs leading-5 text-fg-subtle">
                <KeepWords text={os ? t('lane.locked.why', { repo: lane.name || repoName, os }) : t('lane.locked.whyNoOS', { repo: lane.name || repoName })} />
            </p>
        </div>
    );
}

// "Tested with this release" or "installable, not tested" (alpha.108,
// D-038 §15): information, never a block.
function TestedMark({ mark, os }: { mark: 'tested' | 'not_tested'; os: string }) {
    const { t } = useI18n();
    return (
        <span
            title={t(mark === 'tested' ? 'lane.testedHint' : 'lane.notTestedHint', { os })}
            className={`rounded px-1.5 py-0.5 text-xs font-medium ${mark === 'tested' ? 'bg-success/10 text-success' : 'bg-surface-2 text-fg-subtle'}`}
            data-tested={mark}
        >
            {t(mark === 'tested' ? 'lane.tested' : 'lane.notTested')}
        </span>
    );
}

// Refusals with their own after-moves wording (alpha.104 review).
const AFTER_MOVES_CODES: ReadonlySet<string> = new Set(['REMOVAL_PLAN_CHANGED', 'REMOVAL_WOULD_REMOVE_OTHERS', 'REMOVAL_SIMULATION_FAILED', 'REMOVAL_TOOLS_BOUND']);

// The installed PHP versions the tools can move to: every other installed
// version, newest first.
// Araçların taşınabileceği kurulu PHP sürümleri.
function otherVersions(info: PHPToolsInfo | null, removed: string): string[] {
    if (!info || info.state !== 'read') return [];
    return info.versions.map((usage) => usage.version).filter((version) => version !== removed);
}

// "Used by 3 sites, Webmail, phpMyAdmin" beside a PHP version (alpha.104, B).
// Bir PHP sürümünün yanında onu kimin kullandığı.
function VersionUsage({ info, version, toolName }: { info: PHPToolsInfo; version: string; toolName: (tool: string) => string }) {
    const { t } = useI18n();
    if (info.state !== 'read') return null;
    const usage = info.versions.find((item) => item.version === version);
    if (!usage) return null;
    const who: string[] = [];
    if (usage.sites > 0) who.push(t(usage.sites === 1 ? 'services.version.oneSite' : 'services.version.sites', { count: usage.sites }));
    for (const tool of usage.tools) who.push(toolName(tool));
    return (
        <span className="text-xs text-fg-muted" data-version-usage={version} title={usage.site_names.join(', ') || undefined}>
            {who.length > 0 ? t('services.version.usedBy', { who: who.join(', ') }) : t('services.version.unused')}
        </span>
    );
}

// What removing one PHP version takes, before the button (alpha.104, C):
// the sites on it (moved in each site's settings), the tools on it (moved
// here, verified, before the removal), and the package manager's answer.
// Tek PHP sürümünü kaldırmanın aldıkları, düğmeden önce.
function VersionRemovalImpact({ name, whole, serviceId, version, read, onRetry, targets, versions, onRetryVersions, moveTo, onMoveTo, moving, nameOf, onRemoveComponent, onRemoveWhole }: {
    name: string;
    /** The component's own name, for "remove it with all its versions". */
    whole: string;
    serviceId: string;
    version: string;
    read: RemovalRead;
    onRetry: () => void;
    targets: string[];
    /** Whether the installed versions were read: "no other version" is said
     *  only when they were. / Kurulu sürümler okundu mu. */
    versions: 'checking' | 'read' | 'unknown';
    onRetryVersions: () => void;
    moveTo: string;
    onMoveTo: (version: string) => void;
    moving: boolean;
    nameOf: (id: string) => string;
    onRemoveComponent?: (id: string) => void;
    onRemoveWhole?: () => void;
}) {
    const { t } = useI18n();
    if (read.state === 'checking') return <div className="mb-3" data-removal-impact="checking"><Checking label={t('services.removal.checkingVersion', { name })} /></div>;
    if (read.state === 'refused') {
        return (
            <div className="mb-3" data-removal-impact="refused">
                <RemovalAnswer verdict="blocked" subject={name} causes={[]} steps={[]} notes={[]}><ErrorBanner error={read.error} /></RemovalAnswer>
            </div>
        );
    }
    if (read.state === 'unknown') return <div className="mb-3" data-removal-impact="unknown"><CouldNotCheck text={t('services.removal.unknownVersion', { name })} onRetry={onRetry} /></div>;
    const { impact } = read;
    const sim = impact.simulation;
    const hosted = impact.hosted && impact.hosted.count > 0 ? impact.hosted : null;
    const shown = hosted ? hosted.names.slice(0, REMOVAL_IMPACT_NAMES_SHOWN) : [];
    const more = hosted ? hosted.count - shown.length : 0;
    const plan = impact.plan;
    const sitesBlock = Boolean(hosted?.blocks_removal) || removalPlanRefused(plan);
    // The move is offered only when the tools are the one thing in the way:
    // with sites on the version or packages the removal would also take,
    // moving the tools would not make the removal possible.
    // Taşıma yalnız araçlar tek engel olduğunda sunulur.
    const toolsBound = (sim?.bound_tools.length ?? 0) > 0 && !impact.hosted?.blocks_removal
        && sim?.state === 'checked' && sim.collateral.length === 0;
    const target = targets.includes(moveTo) ? moveTo : targets[0] ?? '';
    const findings = sim ? simulationFindings(t, { name, whole, serviceId, simulation: sim, nameOf, version, onRemoveComponent, onRemoveWhole }) : NO_FINDINGS;
    const causes: RemovalItem[] = [];
    const steps: RemovalItem[] = [];
    if (hosted && !plan) {
        causes.push({ key: 'sites', line: 'sites', text: t('services.version.sitesOn', { count: hosted.count, version, names: shown.join(', ') + (more > 0 ? ' ' + t('services.removal.more', { n: more }) : '') }) });
        if (sitesBlock) steps.push({ key: 'sites', text: t('services.version.sitesMove'), to: '/domains', linkText: t('services.version.sitesLink') });
    }
    causes.push(...findings.causes);
    steps.push(...findings.steps);
    // Tools on the version with another version to move to: removable after
    // the move. With no other version installed it cannot go now.
    // Araçlar taşınabiliyorsa taşımadan sonra kaldırılabilir.
    const moveOpen = toolsBound && !(versions === 'read' && targets.length === 0);
    if (moveOpen) steps.push({ key: 'move', text: t('services.removal.next.moveTools') });
    const verdict = moveOpen ? 'move' : (sim?.refuses || sitesBlock) ? 'blocked' : 'allowed';
    return (
        <div className="mb-3" data-removal-impact="known">
            <RemovalAnswer
                verdict={verdict}
                subject={name}
                causes={causes}
                steps={steps}
                notes={findings.notes}
                details={(
                    <>
                        <p className="text-fg-muted">{t('services.removeVersionWarn')}</p>
                        {findings.details.map((item) => <p key={item.key} className="text-fg-muted"><RemovalItemText item={item} /></p>)}
                        <SimulatedList simulation={sim} refused={verdict !== 'allowed'} />
                    </>
                )}
            >
                {toolsBound && (
                    versions === 'checking' ? (
                        <Checking label={t('services.version.versionsChecking')} />
                    ) : versions === 'unknown' ? (
                        <div data-version-move="unknown"><CouldNotCheck text={t('services.version.versionsUnknown')} onRetry={onRetryVersions} /></div>
                    ) : targets.length > 0 ? (
                        <label className="flex flex-wrap items-center gap-2 text-fg" data-version-move="">
                            <span>{t('services.version.moveLabel')}</span>
                            <select
                                value={target}
                                onChange={(event) => onMoveTo(event.target.value)}
                                disabled={moving}
                                className="rounded-lg border border-border-strong bg-surface px-2 py-1 font-mono text-sm text-fg max-sm:min-h-11 field-sm"
                            >
                                {targets.map((option) => <option key={option} value={option}>PHP {option}</option>)}
                            </select>
                            <span className="text-xs text-fg-muted">{t('services.version.moveHint')}</span>
                        </label>
                    ) : (
                        <p className="text-fg-muted" data-version-move="none">{t('services.version.moveNone')}</p>
                    )
                )}
                {plan && <RemovalPlanGroups plan={plan} name={name} nameOf={nameOf} keepTogether={false} onKeepTogether={() => {}} busy={moving} />}
                {/* alpha.108 (D-038 §13): what the server's own traces show. */}
                <RemovalTracesNote traces={sim?.traces} name={name} />
                {moving && toolsBound && (
                    <div className="flex items-start gap-2 text-sm text-fg-muted" data-version-moving="">
                        <span className="mt-0.5 shrink-0"><Spinner size="xs" label={t('services.version.movingWait', { version: target })} /></span>
                        <span aria-hidden="true">{t('services.version.movingWait', { version: target })}</span>
                    </div>
                )}
            </RemovalAnswer>
        </div>
    );
}

// A move before a removal that did not complete, said exactly (alpha.104).
// Tamamlanmayan taşıma, tam olarak.
function MoveFailureNote({ failure, removed, toolName }: { failure: PHPToolMoveFailure; removed: string; toolName: (tool: string) => string }) {
    const { t } = useI18n();
    const parts: string[] = [];
    if (failure.moved.length > 0) parts.push(t('services.version.moveDone', { tools: failure.moved.map(toolName).join(', '), version: failure.version }));
    const reason = phpToolCauseText(t, failure.cause, failure.detail || failure.error);
    if (failure.tool) {
        parts.push(failure.restored
            ? t('services.version.moveRestored', { tool: toolName(failure.tool), version: failure.version, previous: failure.previous || removed, reason })
            : t('services.version.moveNotRestored', { tool: toolName(failure.tool), version: failure.version, reason: failure.cause && failure.error ? reason + ' — ' + t('component.phpTool.cause.other', { detail: failure.error }) : reason }));
    } else if (failure.error) {
        parts.push(failure.error);
    }
    if (failure.not_attempted.length > 0) parts.push(t('services.version.moveNotAttempted', { tools: failure.not_attempted.map(toolName).join(', ') }));
    // A lost removal answer after the moves: whether the version went is
    // not known, so "was not removed" is not said.
    // Taşımalardan sonra kaybolan yanıt: sürümün gidip gitmediği bilinmez.
    parts.push(failure.code === 'REMOVAL_UNKNOWN_AFTER_MOVES'
        ? t('services.version.removalUnknown', { version: removed })
        : t('services.version.moveKept', { version: removed }));
    return (
        <div className="mb-3 rounded-lg border border-danger/30 bg-danger/5 p-3 text-sm text-fg" data-version-move-failure={failure.tool}>
            {parts.map((part, index) => <p key={index} className={index > 0 ? 'mt-1' : undefined}><KeepWords text={part} /></p>)}
        </div>
    );
}

function RepositoryActionConfirmationDialog({
    action,
    repositoryName,
    confirmDisabled,
    onCancel,
    onConfirm,
}: {
    action: 'enable' | 'disable';
    repositoryName: string;
    confirmDisabled: boolean;
    onCancel: () => void;
    onConfirm: () => void;
}) {
    const { t } = useI18n();
    const key = (suffix: 'title' | 'description' | 'button') => (
        ('services.repo.confirm.' + action + '.' + suffix) as Parameters<typeof t>[0]
    );
    // Opened from inside the install dialogue, so it stacks above it and takes
    // Escape while it is there.
    // Kurulum diyalogunun icinden acilir; onun ustunde durur ve oradayken
    // Escape'i o alir.
    return (
        <Dialog
            id='repository-action-confirm'
            stacked
            title={t(key('title'), { name: repositoryName })}
            description={t(key('description'), { name: repositoryName })}
            onDismiss={onCancel}
            actions={
                <>
                    <Button variant='secondary' autoFocus onClick={onCancel}>
                        {t('common.cancel')}
                    </Button>
                    <Button
                        variant={action === 'disable' ? 'danger' : 'primary'}
                        icon={Layers}
                        disabled={confirmDisabled}
                        onClick={onConfirm}
                    >
                        {t(key('button'))}
                    </Button>
                </>
            }
        />
    );
}

// What the webmail cleanup removes, as the Agent names it: the Roundcube tree
// (webmailBaseDir), the copies an interrupted install or removal leaves beside
// it (roundcubeStageName / roundcubeRetirementName), the Nginx entry
// (webmailConfPath) and the inactive webmail socket (WebmailSocketPath).
// Web postası temizliğinin sildikleri, Agent'ın adlandırdığı gibi.
const WEBMAIL_CLEANUP_PATHS: { paths: string[]; key: Parameters<ReturnType<typeof useI18n>['t']>[0] }[] = [
    { paths: ['/var/lib/celikpanel-webmail'], key: 'services.cleanupWebmailPath.tree' },
    { paths: ['/var/lib/.celikpanel-webmail.stage', '/var/lib/.celikpanel-webmail.retired*', '/var/lib/..celikpanel-webmail.stage.retired*'], key: 'services.cleanupWebmailPath.copies' },
    { paths: ['/etc/nginx/conf.d/celikpanel-webmail.conf'], key: 'services.cleanupWebmailPath.nginx' },
    { paths: ['/run/celikpanel-webmail.sock'], key: 'services.cleanupWebmailPath.socket' },
];

// What a removal affects on this server, as the Panel answers
// GET /api/v1/service/removal-impact (alpha.100, owner decision 2026-10-22).
// The Panel reads only what it already holds — the catalogue, the stored
// component record and its database — and reports the uninstall path's own
// conditions. The dialog reads it once when it opens: a read that fails or
// takes longer than its bound says so and the removal stays allowed (the
// Panel's own refusals still apply when Remove is pressed).
// Kaldırmanın bu sunucuda neyi etkilediği, Panel'in yanıtıyla. Pencere bir
// kez okur; okunamazsa söyler ve kaldırma yine izinlidir.
export type RemovalHostedKind = 'sites' | 'php_sites' | 'node_sites' | 'databases' | 'mail_addresses' | 'mail_domains' | 'mailboxes'
    | 'certificates' | 'firewall' | 'unrecorded' | 'vpn_peers' | 'ftp_accounts';
export interface RemovalImpact {
    /** 'carried' (slice S3): the database tool comes with the panel; no package is removed. */
    removal: 'packages' | 'webmail_tree' | 'unsupported' | 'runtime_tree' | 'carried';
    has_units: boolean;
    setup_required: boolean;
    package_family: string;
    packages: string[];
    all_versions: boolean;
    firewall_ports: string[];
    mail_filter_rewired: boolean;
    database_tools_reconfigured: boolean;
    required_by: string[];
    /** alpha.118: installed web admin tools made for this engine alone; [] from an older Panel. */
    companion_tools: string[];
    bundles: { id: string; name_code: string }[];
    hosted: {
        kind: RemovalHostedKind; count: number; names: string[]; blocks_removal: boolean;
        firewall?: { known: boolean; enabled: boolean; open_ports: number };
    } | null;
    /** alpha.104: the package manager's own answer for this exact removal. */
    simulation: RemovalSimulation | null;
    /** alpha.104: one version of a runtime ("8.4"), or ''. */
    version: string;
    /** alpha.123 (D-045): the dependency rule's answer; null from an older Panel. */
    plan: RemovalPlan | null;
}

// What the package manager says the removal would take (alpha.104, after the
// Frankfurt removal of PHP-FPM 8.4 that also purged phpMyAdmin): exactly
// these packages; anything it would take that the removal does not name
// refuses the removal; the PHP tools running on the PHP being removed.
// Paket yöneticisinin bu kaldırma için yanıtı.
export interface RemovalSimulation {
    state: 'checked' | 'busy' | 'unknown' | 'unsupported' | 'not_installed';
    remove: string[];
    collateral: { package: string; reason: 'component' | 'reverse_dependency' | 'would_install'; component: string }[];
    bound_tools: string[];
    default_runtime: boolean;
    refuses: boolean;
    /** alpha.107 (D-038 §8): a database engine is removed, not purged; where its data stays. */
    keeps_data?: boolean;
    data_paths?: string[];
    /** alpha.108 (D-038 §2): PostgreSQL clusters of this removal that still hold databases, or could not be asked. */
    holds_databases?: string[];
    databases_unknown?: string[];
    /** alpha.130: PostgreSQL clusters ("16/main") removed with it: their configuration, data and logs. */
    removes_clusters?: string[];
    /** alpha.108 (D-038 §13): the system's own traces of use outside CelikPanel. */
    traces?: RemovalTraces;
}
const SIMULATION_STATES: ReadonlySet<string> = new Set(['checked', 'busy', 'unknown', 'unsupported', 'not_installed']);
const COLLATERAL_REASONS: ReadonlySet<string> = new Set(['component', 'reverse_dependency', 'would_install']);
// The Agent's PHP tool names and their components.
// Agent'ın PHP aracı adları ve bileşenleri.
export const PHP_TOOL_SERVICE: Record<string, string> = { webmail: 'roundcube', phpmyadmin: 'phpmyadmin', phppgadmin: 'phppgadmin' };

function decodeRemovalSimulation(value: unknown): RemovalSimulation | null {
    if (value === undefined || value === null) return null;
    const unknown: RemovalSimulation = { state: 'unknown', remove: [], collateral: [], bound_tools: [], default_runtime: false, refuses: false };
    if (typeof value !== 'object') return unknown;
    const v = value as Record<string, unknown>;
    if (typeof v.state !== 'string' || !SIMULATION_STATES.has(v.state) || !isStrings(v.remove) || !isStrings(v.bound_tools)
        || typeof v.default_runtime !== 'boolean' || typeof v.refuses !== 'boolean' || !Array.isArray(v.collateral)) return unknown;
    const collateral: RemovalSimulation['collateral'] = [];
    for (const item of v.collateral) {
        const c = item as Record<string, unknown> | null;
        if (!c || typeof c !== 'object' || typeof c.package !== 'string' || typeof c.reason !== 'string' || !COLLATERAL_REASONS.has(c.reason)) return unknown;
        collateral.push({ package: c.package, reason: c.reason as RemovalSimulation['collateral'][number]['reason'], component: typeof c.component === 'string' ? c.component : '' });
    }
    if (!v.bound_tools.every((tool) => PHP_TOOL_SERVICE[tool] !== undefined)) return unknown;
    return {
        state: v.state as RemovalSimulation['state'], remove: v.remove, collateral, bound_tools: v.bound_tools,
        default_runtime: v.default_runtime, refuses: v.refuses,
        ...(v.keeps_data === true ? { keeps_data: true, data_paths: isStrings(v.data_paths) ? v.data_paths : [] } : {}),
        ...(isStrings(v.holds_databases) && v.holds_databases.length > 0 ? { holds_databases: v.holds_databases } : {}),
        ...(isStrings(v.databases_unknown) && v.databases_unknown.length > 0 ? { databases_unknown: v.databases_unknown } : {}),
        ...(isStrings(v.removes_clusters) && v.removes_clusters.length > 0 ? { removes_clusters: v.removes_clusters } : {}),
        traces: decodeRemovalTraces(v),
    };
}
const REMOVAL_HOSTED_KINDS: ReadonlySet<string> = new Set(['sites', 'php_sites', 'node_sites', 'databases', 'mail_addresses', 'mail_domains', 'mailboxes', 'certificates', 'firewall', 'unrecorded', 'vpn_peers', 'ftp_accounts']);
// How long the dialog waits for the read before it says it could not read.
// The read includes the package manager's own simulation, which the Panel
// bounds at 30 seconds (alpha.104).
// Okumanın sınırı; sonra okunamadığını söyler. Okuma paket yöneticisinin
// benzetimini de içerir.
export const REMOVAL_IMPACT_READ_BOUND_MS = 40_000;
// How many hosted names the dialog shows; the rest is "+N more".
export const REMOVAL_IMPACT_NAMES_SHOWN = 5;

const isStrings = (value: unknown): value is string[] => Array.isArray(value) && value.every((item) => typeof item === 'string');

// The answer's shape is the contract; anything else is "could not be read".
// Yanıtın biçimi sözleşmedir; başka her şey "okunamadı"dır.
export function decodeRemovalImpact(value: unknown): RemovalImpact | null {
    if (!value || typeof value !== 'object') return null;
    const v = value as Record<string, unknown>;
    if (v.removal !== 'packages' && v.removal !== 'webmail_tree' && v.removal !== 'unsupported' && v.removal !== 'runtime_tree' && v.removal !== 'carried') return null;
    if (typeof v.has_units !== 'boolean' || typeof v.setup_required !== 'boolean') return null;
    if (typeof v.package_family !== 'string' || !isStrings(v.packages) || !isStrings(v.firewall_ports) || !isStrings(v.required_by)) return null;
    if (typeof v.all_versions !== 'boolean' || typeof v.mail_filter_rewired !== 'boolean' || typeof v.database_tools_reconfigured !== 'boolean') return null;
    if (!Array.isArray(v.bundles) || !v.bundles.every((b) => b && typeof b === 'object' && typeof (b as { id?: unknown }).id === 'string' && typeof (b as { name_code?: unknown }).name_code === 'string')) return null;
    let hosted: RemovalImpact['hosted'] = null;
    if (v.hosted !== null) {
        const h = v.hosted as Record<string, unknown> | undefined;
        if (!h || typeof h !== 'object' || typeof h.kind !== 'string' || !REMOVAL_HOSTED_KINDS.has(h.kind)) return null;
        if (typeof h.count !== 'number' || !Number.isInteger(h.count) || h.count < 0 || !isStrings(h.names) || typeof h.blocks_removal !== 'boolean') return null;
        hosted = { kind: h.kind as RemovalHostedKind, count: h.count, names: h.names, blocks_removal: h.blocks_removal };
        if (h.firewall !== undefined) {
            const f = h.firewall as Record<string, unknown> | null;
            if (!f || typeof f !== 'object' || typeof f.known !== 'boolean' || typeof f.enabled !== 'boolean'
                || typeof f.open_ports !== 'number' || !Number.isInteger(f.open_ports) || f.open_ports < 0) return null;
            hosted.firewall = { known: f.known, enabled: f.enabled, open_ports: f.open_ports };
        }
    }
    return {
        removal: v.removal,
        has_units: v.has_units,
        setup_required: v.setup_required,
        package_family: v.package_family,
        packages: v.packages,
        all_versions: v.all_versions,
        firewall_ports: v.firewall_ports,
        mail_filter_rewired: v.mail_filter_rewired,
        database_tools_reconfigured: v.database_tools_reconfigured,
        required_by: v.required_by,
        companion_tools: isStrings(v.companion_tools) ? v.companion_tools : [],
        bundles: (v.bundles as { id: string; name_code: string }[]).map((b) => ({ id: b.id, name_code: b.name_code })),
        hosted,
        simulation: decodeRemovalSimulation(v.simulation),
        version: typeof v.version === 'string' ? v.version : '',
        plan: decodeRemovalPlan(v.plan),
    };
}

type RemovalRead = { state: 'checking' } | { state: 'known'; impact: RemovalImpact } | { state: 'unknown' } | { state: 'refused'; error: ApiError };
// A component the Panel never removes from this dialog answers with its own
// refusal: that is a known answer, said in its own words, not "could not be read".
// Panel'in bu pencereden hiç kaldırmadığı bileşen kendi reddiyle yanıtlar.
const REMOVAL_REFUSAL_CODES: ReadonlySet<string> = new Set(['NATIVE_CRON_REMOVAL_REFUSED', 'DNS_ENGINE_WORKFLOW_REQUIRED']);

// One read when the dialog opens, bounded; Retry reads again. A read never
// starts a change.
// Pencere açılınca tek okuma, sınırlı; Yeniden dene yine yalnız okur.
function useRemovalImpact(serviceId: string, enabled: boolean, packageName = '', nodeVersion = ''): { read: RemovalRead; retry: () => void } {
    const [read, setRead] = useState<RemovalRead>({ state: 'checking' });
    const [attempt, setAttempt] = useState(0);
    useEffect(() => {
        if (!enabled) return;
        let settled = false;
        const controller = typeof AbortController === 'undefined' ? null : new AbortController();
        setRead({ state: 'checking' });
        const finish = (next: RemovalRead) => {
            if (settled) return;
            settled = true;
            setRead(next);
        };
        const bound = setTimeout(() => {
            controller?.abort();
            finish({ state: 'unknown' });
        }, REMOVAL_IMPACT_READ_BOUND_MS);
        (async () => {
            try {
                const query = `service_id=${encodeURIComponent(serviceId)}${packageName ? `&package=${encodeURIComponent(packageName)}` : ''}${nodeVersion ? `&version=${encodeURIComponent(nodeVersion)}` : ''}`;
                const response = await fetch(`/api/v1/service/removal-impact?${query}`, {
                    cache: 'no-store',
                    ...(controller ? { signal: controller.signal } : {}),
                });
                if (!response.ok) {
                    const error = await readApiError(response);
                    finish(error.code && REMOVAL_REFUSAL_CODES.has(error.code) ? { state: 'refused', error } : { state: 'unknown' });
                    return;
                }
                const impact = decodeRemovalImpact(await response.json());
                finish(impact ? { state: 'known', impact } : { state: 'unknown' });
            } catch {
                finish({ state: 'unknown' });
            } finally {
                clearTimeout(bound);
            }
        })();
        return () => {
            settled = true;
            clearTimeout(bound);
            controller?.abort();
        };
    }, [serviceId, enabled, attempt, packageName, nodeVersion]);
    return { read, retry: () => setAttempt((n) => n + 1) };
}

// The removed and kept sentences, by what the uninstall path does for this
// component (service_install_handler.go handleServiceUninstall →
// Agent.UninstallService / Agent.RemoveRoundcube; package_removal_plan.go
// since alpha.104: apt-get purge with the exact simulated list, pacman -Rns
// --noconfirm). Each key is a sentence this dialog may say.
// Silinen ve kalan cümleler, kaldırma yolunun bu bileşen için yaptığına göre.
export function removalSentences(impact: RemovalImpact): { removed: TranslationKey[]; kept: TranslationKey[]; warnings: TranslationKey[]; command: string | null } {
    if (impact.removal === 'webmail_tree') {
        return { removed: ['services.removal.removed.webmailTree'], kept: ['services.removal.kept.webmailTree'], warnings: [], command: null };
    }
    // No catalogue packages on this package manager: the Agent refuses, so
    // nothing is said to be removed (Agent.UninstallService).
    if (impact.removal === 'unsupported') {
        return { removed: ['services.removal.removed.unsupported'], kept: [], warnings: [], command: null };
    }
    // The database tool (slice S3): no package; its entry's own removal note is said instead.
    if (impact.removal === 'carried') return { removed: [], kept: [], warnings: [], command: null };
    // Units are stopped first only when the catalogue names some; a tool
    // without units has nothing to stop. Since alpha.104 apt purges exactly
    // the list its own simulation showed: the packages, the packages of the
    // removed version and what only this removal leaves unused; pacman -Rns
    // takes the dependencies nothing else needs.
    const removed: TranslationKey[] = impact.has_units ? ['services.removal.removed.stopUnits'] : [];
    let command: string | null = null;
    // alpha.107 (D-038 §8): a database engine is removed, not purged: its
    // clusters, databases and configuration stay where the dialogue says.
    if (impact.simulation?.keeps_data) {
        removed.push(impact.package_family === 'pacman' ? 'services.removal.removed.pacman' : 'services.removal.removed.aptKeepData');
        if (impact.all_versions) removed.push('services.removal.removed.allVersions');
        return {
            removed,
            kept: ['services.removal.kept.engineData'],
            warnings: [],
            command: impact.package_family === 'pacman' ? 'pacman -Rns' : 'apt-get remove',
        };
    }
    if (impact.package_family === 'apt') {
        removed.push('services.removal.removed.apt');
        command = 'apt-get purge';
    } else if (impact.package_family === 'pacman') {
        removed.push('services.removal.removed.pacman');
        command = 'pacman -Rns';
    } else {
        removed.push('services.removal.removed.packages');
    }
    // alpha.130: its PostgreSQL clusters go with it, so none stays to claim a port.
    if (impact.simulation?.removes_clusters?.length) removed.push('services.removal.removed.pgClusters');
    if (impact.all_versions) removed.push('services.removal.removed.allVersions');
    if (impact.mail_filter_rewired) removed.push('services.removal.removed.mailFilter');
    if (impact.database_tools_reconfigured) removed.push('services.removal.removed.databaseTools');
    const warnings: TranslationKey[] = impact.hosted?.kind === 'databases' ? ['services.removal.warn.databaseFiles'] : [];
    return { removed, kept: ['services.removal.kept.packages'], warnings, command };
}

// One line of a removal answer (alpha.106): a cause, a next action, a note
// or a detail. `line`, `sentence` and `sim` keep the names the evidence and
// the tests read; an action is a link to the page where it is taken, or a
// button that opens the next removal.
// Kaldırma yanıtının tek satırı: neden, sonraki eylem, not ya da ayrıntı.
type RemovalItem = {
    key: string;
    text: string;
    line?: string;
    sentence?: string;
    sim?: string;
    to?: string;
    linkText?: string;
    onClick?: () => void;
};
type RemovalFindings = { causes: RemovalItem[]; steps: RemovalItem[]; details: RemovalItem[]; notes: RemovalItem[]; named: Set<string> };
type Translate = (key: TranslationKey, vars?: Record<string, string | number>) => string;

// What the package manager's answer means for this removal (alpha.104; since
// alpha.106 the answer first, D-024): each cause once, in plain words; the
// next action beside it, with the way to take it; the package manager's own
// explanation only in Details. A read that could not run is a note and the
// removal stays allowed (the Agent checks again when it is pressed).
// Paket yöneticisinin yanıtı: her neden bir kez, sade sözle; sonraki eylem
// yanında; paket yöneticisinin açıklaması yalnız Ayrıntılar'da.
export function simulationFindings(t: Translate, { name, whole, serviceId, simulation, nameOf, version, onRemoveComponent, onRemoveWhole }: {
    name: string;
    whole: string;
    serviceId: string;
    simulation: RemovalSimulation;
    nameOf: (id: string) => string;
    version: string;
    onRemoveComponent?: (id: string) => void;
    onRemoveWhole?: () => void;
}): RemovalFindings {
    const causes: RemovalItem[] = [];
    const steps: RemovalItem[] = [];
    const details: RemovalItem[] = [];
    const notes: RemovalItem[] = [];
    const named = new Set<string>();
    const removeFirst = (component: string) => {
        if (named.has(component)) return;
        named.add(component);
        steps.push({
            key: `remove-${component}`,
            text: t('services.removal.next.remove', { component: nameOf(component) }),
            ...(onRemoveComponent ? { onClick: () => onRemoveComponent(component) } : {}),
        });
    };
    const tools = simulation.bound_tools.map((tool) => PHP_TOOL_SERVICE[tool] ?? tool);
    if (tools.length > 0) {
        const names = tools.map(nameOf).join(', ');
        causes.push({ key: 'tools', sim: 'tools', text: version
            ? t('services.removal.why.tools', { names, version })
            : t('services.removal.why.toolsAll', { names, name }) });
        // A version's tools move to another version (said by the move
        // itself); a whole component's tools are removed first.
        // Sürümün araçları taşınır; bileşenin tamamında araçlar önce kaldırılır.
        for (const tool of tools) {
            if (version) named.add(tool);
            else removeFirst(tool);
        }
    }
    if (simulation.state === 'checked' && simulation.collateral.length > 0) {
        const byComponent = new Map<string, string[]>();
        const depends: string[] = [];
        const installs: string[] = [];
        let own: string[] = [];
        for (const item of simulation.collateral) {
            if (item.reason === 'component' && item.component === serviceId) {
                own = [...own, item.package];
            } else if (item.reason === 'component' && item.component) {
                byComponent.set(item.component, [...(byComponent.get(item.component) ?? []), item.package]);
            } else if (item.reason === 'would_install') {
                installs.push(item.package);
            } else {
                depends.push(item.package);
            }
        }
        for (const [component, packages] of byComponent) {
            causes.push({ key: `component-${component}`, sim: `component-${component}`, text: t('services.removal.why.component', { component: nameOf(component), packages: packages.join(', ') }) });
            removeFirst(component);
        }
        if (own.length > 0) {
            causes.push({ key: 'default', sim: 'default', text: t('services.removal.why.default', { packages: own.join(', '), name: whole }) });
            if (version) steps.push({ key: 'remove-all', text: t('services.removal.next.removeAll', { name: whole }), ...(onRemoveWhole ? { onClick: onRemoveWhole } : {}) });
        }
        if (depends.length > 0) {
            causes.push({ key: 'depends', sim: 'depends', text: t('services.removal.why.depends', { packages: depends.join(', ') }) });
            steps.push({ key: 'depends', text: t('services.removal.next.depends') });
        }
        details.push({ key: 'collateral', sim: 'collateral', text: t('services.removal.sim.refused', { name }) });
        if (installs.length > 0) details.push({ key: 'installs', sim: 'installs', text: t('services.removal.sim.installs', { packages: installs.join(', ') }) });
    }
    // alpha.108: a PostgreSQL cluster of this removal still holds databases.
    if (simulation.holds_databases?.length) {
        causes.push({ key: 'pg-holds', sim: 'pg-holds', text: t('pgc.removal.holds', { list: simulation.holds_databases.join('; ') }) });
    }
    if (simulation.databases_unknown?.length) {
        causes.push({ key: 'pg-unknown', sim: 'pg-unknown', text: t('pgc.removal.unknown', { list: simulation.databases_unknown.join(', ') }) });
    }
    if (simulation.refuses && causes.length === 0) causes.push({ key: 'other', text: t('services.removal.why.other') });
    if (simulation.state === 'busy') notes.push({ key: 'busy', sim: 'busy', text: t('services.removal.sim.busy') });
    if (simulation.state === 'unknown') notes.push({ key: 'unknown', sim: 'unknown', text: t('services.removal.sim.unknown') });
    return { causes, steps, details, notes, named };
}

const NO_FINDINGS: RemovalFindings = { causes: [], steps: [], details: [], notes: [], named: new Set() };

// Whether the Panel would refuse this removal as things are: no package list
// on this package manager (Agent.UninstallService), what it hosts
// (SERVICE_HAS_DEPENDENTS) or the package manager's answer (alpha.104). The
// dialog then says so first and offers Close, not Remove (alpha.106).
// Panel bu kaldırmayı şu durumda reddeder mi.
// Where a database engine's data stays (alpha.107): the paths the Agent
// found, or the engine's usual place when it found none yet.
export function removalDataPathsText(impact: RemovalImpact): string {
    const paths = impact.simulation?.data_paths ?? [];
    if (paths.length > 0) return paths.join(', ');
    return impact.package_family === 'pacman' ? '/var/lib/postgres, /var/lib/mysql' : '/var/lib/postgresql, /var/lib/mysql';
}

export function removalRefused(impact: RemovalImpact): boolean {
    return impact.removal === 'unsupported'
        || Boolean(impact.hosted?.blocks_removal && impact.hosted.count > 0)
        || impact.simulation?.refuses === true
        || removalPlanRefused(impact.plan);
}

function RemovalItemText({ item }: { item: RemovalItem }) {
    const text = (
        <span data-removal-line={item.line} data-removal-sentence={item.sentence} data-removal-sim={item.sim}>
            <KeepWords text={item.text} />
        </span>
    );
    if (item.onClick) {
        return (
            <button type="button" onClick={item.onClick} data-removal-action={item.key}
                className="inline-flex items-start text-left align-top font-medium text-primary underline underline-offset-2 hover:no-underline max-sm:min-h-11">
                {text}
            </button>
        );
    }
    return (
        <>
            {text}
            {item.to && <>{' '}<Link to={item.to} className="text-primary underline">{item.linkText}</Link></>}
        </>
    );
}

// Every removal dialog in one order (alpha.106, D-024): the answer first —
// can it be removed now, and why not, one line per cause; then what the
// owner can do, with the way to do it; what the removal affects; and the
// technical part (package list, what apt or pacman does, the package
// manager's own explanation) folded under Details. A refused removal is
// never described as what it "takes".
// Her kaldırma penceresi aynı sırada: önce yanıt ve nedenleri; sonra
// yapılabilecekler; etkilenenler; teknik kısım Ayrıntılar altında.
// A carried component's name as a part of its turn-off sentences ("Turn off the database tool?"; fix round 4 of S3),
// where the interface language has that form; otherwise its name.
function carriedName(id: string, name: string, t: (key: TranslationKey) => string): string {
    const key = `services.carried.name.${id}` as TranslationKey;
    const said = t(key);
    return said === key ? name : said;
}

function RemovalAnswer({ verdict, subject, causes, steps, notes, children, details, sentence }: {
    verdict: 'blocked' | 'move' | 'allowed';
    subject: string;
    /** The answer's own sentence in place of the verdict's (the database tool: "This turns off …"). */
    sentence?: string;
    causes: RemovalItem[];
    steps: RemovalItem[];
    notes: RemovalItem[];
    children?: ReactNode;
    details?: ReactNode;
}) {
    const { t } = useI18n();
    const all = verdict === 'allowed' ? steps : [...steps, { key: 'keep', text: t('services.removal.next.keep', { name: subject }) }];
    return (
        <div className="space-y-3 text-sm" data-removal-verdict={verdict}>
            <div className={verdict === 'allowed' ? undefined : 'rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2'} data-removal-answer="">
                <p className="text-base font-semibold text-fg">
                    <KeepWords text={sentence ?? t(`services.removal.verdict.${verdict}` as TranslationKey, { name: subject })} />
                </p>
                {causes.length > 0 && (
                    <ul className="mt-1 list-disc space-y-1 pl-5 text-fg" data-removal-reasons="">
                        {causes.map((item) => <li key={item.key} data-removal-cause={item.key}><RemovalItemText item={item} /></li>)}
                    </ul>
                )}
            </div>
            {notes.map((item) => <p key={item.key} className="text-fg-muted" data-removal-note={item.key}><RemovalItemText item={item} /></p>)}
            {all.length > 0 && (
                <div data-removal-next="">
                    <p className="font-semibold text-fg">{t('services.removal.nextTitle')}</p>
                    <ul className="mt-1 list-disc space-y-1 pl-5 text-fg">
                        {all.map((item) => <li key={item.key} data-removal-step={item.key}><RemovalItemText item={item} /></li>)}
                    </ul>
                </div>
            )}
            {children}
            {details && (
                <details className="rounded-lg border border-border px-3 py-2" data-removal-details="">
                    <summary className="cursor-pointer select-none font-medium text-fg max-sm:py-2">{t('services.removal.detailsTitle')}</summary>
                    <div className="mt-2 space-y-3">{details}</div>
                </details>
            )}
        </div>
    );
}

function PackageChips({ packages }: { packages: string[] }) {
    return (
        <div className="flex flex-wrap gap-1.5">
            {packages.map((pkg) => <span key={pkg} className="rounded bg-surface-2 px-2 py-0.5 font-mono text-xs text-fg">{pkg}</span>)}
        </div>
    );
}

// The package manager's checked list, in Details: what an allowed removal
// takes, or what a refused one would have taken.
// Paket yöneticisinin denetlediği liste, Ayrıntılar'da.
function SimulatedList({ simulation, refused }: { simulation: RemovalSimulation | null; refused: boolean }) {
    const { t } = useI18n();
    if (simulation?.state !== 'checked' || simulation.remove.length === 0) return null;
    return (
        <div data-removal-exact="">
            <p className="mb-1 text-fg-muted">{t(refused ? 'services.removal.sim.wouldTake' : 'services.removal.sim.exact', { count: simulation.remove.length })}</p>
            <PackageChips packages={simulation.remove} />
        </div>
    );
}

function RemovalImpactSection({
    name,
    subject,
    serviceId,
    read,
    onRetry,
    nameOf,
    bundleNameOf,
    packages,
    onRemoveComponent,
    keepTogether = false,
    onKeepTogether = () => {},
    busy = false,
    removalNote = '',
}: {
    name: string;
    /** Slice S3: the database tool's own sentence of what turning it off does (its entry's removal_note). */
    removalNote?: string;
    /** What this removal removes, as the title names it. / Başlığın adlandırdığı. */
    subject: string;
    serviceId: string;
    read: RemovalRead;
    onRetry: () => void;
    nameOf: (id: string) => string;
    bundleNameOf: (id: string, nameCode: string) => string;
    packages: string[];
    onRemoveComponent?: (id: string) => void;
    keepTogether?: boolean;
    onKeepTogether?: (keep: boolean) => void;
    busy?: boolean;
}) {
    const { t } = useI18n();
    const chips = (
        <div data-removal-packages="">
            <PackageChips packages={packages} />
        </div>
    );
    if (read.state === 'checking') {
        return (
            <div className="space-y-3" data-removal-impact="checking">
                <Checking label={t('services.removal.checking', { name })} />
                {chips}
            </div>
        );
    }
    if (read.state === 'refused') {
        return (
            <div data-removal-impact="refused">
                <RemovalAnswer verdict="blocked" subject={subject} causes={[]} steps={[]} notes={[]}>
                    <ErrorBanner error={read.error} />
                </RemovalAnswer>
            </div>
        );
    }
    if (read.state === 'unknown') {
        return (
            <div className="space-y-3" data-removal-impact="unknown">
                <CouldNotCheck text={t('services.removal.unknown', { name })} onRetry={onRetry} />
                {/* Roundcube is not a package: its removal deletes the webmail tree. */}
                <p className="text-sm text-fg-muted">{removalNote || t(serviceId === 'roundcube' ? 'services.removal.removed.webmailTree' : 'services.uninstallWarn', { name })}</p>
                {chips}
            </div>
        );
    }
    const { impact } = read;
    const sentences = removalSentences(impact);
    const simulation = impact.simulation;
    const plan = impact.plan;
    const refused = removalRefused(impact) || removalPlanRefused(plan, keepTogether);
    const findings = simulation
        ? simulationFindings(t, { name, whole: name, serviceId, simulation, nameOf, version: impact.version, onRemoveComponent })
        : NO_FINDINGS;
    // The firewall and the unrecorded kinds carry no list; a counted kind
    // with nothing in it says nothing. alpha.123: with a plan, what requires
    // it is said once, in the plan's groups.
    const hosted = !plan && impact.hosted && impact.hosted.count > 0 && !['firewall', 'unrecorded'].includes(impact.hosted.kind) ? impact.hosted : null;
    const shown = hosted ? hosted.names.slice(0, REMOVAL_IMPACT_NAMES_SHOWN) : [];
    const more = hosted ? hosted.count - shown.length : 0;
    const causes: RemovalItem[] = [];
    const steps: RemovalItem[] = [];
    const affected: RemovalItem[] = [];
    if (impact.removal === 'unsupported') {
        causes.push({ key: 'unsupported', sentence: 'services.removal.removed.unsupported', text: t('services.removal.removed.unsupported', { name }) });
    }
    if (hosted) {
        const line: RemovalItem = {
            key: 'hosted',
            line: 'hosted',
            text: t(`services.removal.hosted.${hosted.kind}` as TranslationKey, {
                name,
                count: hosted.count,
                names: shown.join(', ') + (more > 0 ? (shown.length > 0 ? ' ' : '') + t('services.removal.more', { n: more }) : ''),
            }),
        };
        if (hosted.blocks_removal) {
            causes.push(line);
            const to = ['sites', 'php_sites', 'node_sites'].includes(hosted.kind) ? '/domains' : hosted.kind === 'databases' ? '/databases' : '';
            steps.push({
                key: 'blocks',
                line: 'blocks',
                text: t('services.removal.blocks', { name }),
                ...(to ? { to, linkText: t(to === '/domains' ? 'services.removal.next.sitesLink' : 'services.removal.next.databasesLink') } : {}),
            });
        } else {
            affected.push(line);
        }
    }
    causes.push(...findings.causes);
    steps.push(...findings.steps);
    if (impact.hosted?.kind === 'firewall') {
        const firewall = impact.hosted.firewall;
        affected.push({
            key: 'firewall',
            line: 'firewall',
            text: !firewall?.known
                ? t('services.removal.hosted.firewall.unknown', { name })
                : firewall.enabled
                    ? t('services.removal.hosted.firewall.on', { name, n: firewall.open_ports })
                    : t('services.removal.hosted.firewall.off', { name }),
        });
    }
    if (impact.hosted?.kind === 'unrecorded' && !plan) affected.push({ key: 'unrecorded', line: 'unrecorded', text: t('services.removal.hosted.unrecorded', { name }) });
    if (impact.setup_required) affected.push({ key: 'setup', line: 'setup', text: t('services.removal.setupRequired', { name }) });
    // A component already named as a cause is not said again (alpha.106).
    // Neden olarak adı geçen bileşen yeniden söylenmez.
    const requiredBy = plan ? [] : impact.required_by.filter((id) => !findings.named.has(id));
    if (requiredBy.length > 0) {
        affected.push({ key: 'required', line: 'required', text: t('services.removal.requiredBy', { name, names: requiredBy.map(nameOf).join(', ') }) });
    }
    for (const bundle of impact.bundles) {
        affected.push({ key: `bundle-${bundle.id}`, line: `bundle-${bundle.id}`, text: t('services.removal.bundle', { bundle: bundleNameOf(bundle.id, bundle.name_code) }) });
    }
    // The database tool (slice S3, decision f): turned off, nothing depends on it, and its one port closes.
    // Veritabanı aracı kapatılır; ona bağlı bir şey yoktur, tek portu kapanır.
    const carried = impact.removal === 'carried';
    const nothing = !carried && !plan && affected.length === 0 && causes.length === 0;
    if (impact.firewall_ports.length > 0) {
        affected.push({ key: 'ports', line: 'ports', text: t(carried ? 'services.carried.ports' : 'services.removal.ports', { ports: impact.firewall_ports.join(', ') }) });
    }
    const affectedList = (title: TranslationKey) => (
        <div data-removal-affected="">
            <p className="font-semibold text-fg">{t(title)}</p>
            {nothing && <p className="mt-1 text-fg-muted" data-removal-nothing="">{t('services.removal.nothing', { name })}</p>}
            {affected.length > 0 && (
                <ul className="mt-1 list-disc space-y-1 pl-5 text-fg">
                    {affected.map((item) => <li key={item.key}><RemovalItemText item={item} /></li>)}
                </ul>
            )}
        </div>
    );
    const warnings = sentences.warnings.map((key) => (
        <p key={key} className="rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-fg" data-removal-warning={key}>{t(key, { name })}</p>
    ));
    // Without a package list nothing is removed: the cause says so and
    // Details has nothing to add.
    // Paket listesi yoksa hiçbir şey kaldırılmaz; neden bunu söyler.
    const removedPart = impact.removal === 'unsupported' || impact.removal === 'carried' ? null : (
        <div data-removal-removed="">
            <p className="font-semibold text-fg">{t(refused ? 'services.removal.wouldTitle' : 'services.removal.removedTitle')}</p>
            {sentences.removed.map((key) => <p key={key} className="mt-1 text-fg-muted" data-removal-sentence={key}>{t(key, { name, clusters: simulation?.removes_clusters?.join(', ') ?? '' })}</p>)}
            {findings.details.map((item) => <p key={item.key} className="mt-1 text-fg-muted"><RemovalItemText item={item} /></p>)}
            <div className="mt-2">
                {simulation?.state === 'checked' && simulation.remove.length > 0
                    ? <SimulatedList simulation={simulation} refused={refused} />
                    : impact.packages.length > 0 && chips}
            </div>
            {sentences.command && (
                <p className="mt-1 text-xs text-fg-subtle" data-removal-command="">
                    {t('services.removal.command')} <span className="font-mono">{sentences.command}</span>
                </p>
            )}
            {refused && warnings.length > 0 && <div className="mt-2">{warnings}</div>}
        </div>
    );
    const keptPart = sentences.kept.length > 0 && (
        <div data-removal-kept="">
            <p className="font-semibold text-fg">{t('services.removal.keptTitle')}</p>
            {sentences.kept.map((key) => <p key={key} className="mt-1 text-fg-muted" data-removal-sentence={key}><KeepWords text={t(key, { name, paths: removalDataPathsText(impact) })} /></p>)}
        </div>
    );
    return (
        // The answer first (D-024): can it go now, why not, what to do; what
        // the server loses; the technical part under Details. Red stays on the
        // Remove button only.
        // Önce yanıt; sonra kaybedilenler; teknik kısım Ayrıntılar altında.
        <div data-removal-impact="known">
            <RemovalAnswer
                verdict={refused ? 'blocked' : 'allowed'}
                subject={subject}
                sentence={carried && !refused ? t('services.carried.verdict', { name: carriedName(serviceId, subject, t) }) : undefined}
                causes={causes}
                steps={steps}
                notes={findings.notes}
                details={(refused && affected.length > 0) || removedPart || keptPart ? (
                    <>
                        {refused && affected.length > 0 && affectedList('services.removal.alsoTitle')}
                        {removedPart}
                        {keptPart}
                    </>
                ) : undefined}
            >
                {plan && <RemovalPlanGroups plan={plan} name={name} nameOf={nameOf} keepTogether={keepTogether} onKeepTogether={onKeepTogether} busy={busy} onRemoveComponent={onRemoveComponent} />}
                {!refused && (affected.length > 0 || nothing) && affectedList('services.removal.affectedTitle')}
                {!refused && warnings}
                {removalNote && <p className="rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-fg" data-removal-note="">{removalNote}</p>}
                {/* alpha.108 (D-038 §13): what the server's own traces show. */}
                <RemovalTracesNote traces={simulation?.traces} name={name} />
            </RemovalAnswer>
        </div>
    );
}

// A refused removal's buttons (alpha.106): Close is the action; the danger
// button stays, visibly unavailable, and says why in its own label.
// Reddedilen kaldırmanın düğmeleri: Kapat asıl eylemdir; tehlike düğmesi
// görünür biçimde kullanılamaz ve etiketinde nedenini söyler.
function RefusedActions({ onClose, busy }: { onClose: () => void; busy: boolean }) {
    const { t } = useI18n();
    return (
        <>
            <Button variant="danger" disabled title={t('services.removal.refusedButton')} data-removal-cant="">{t('services.removal.cantButton')}</Button>
            <Button variant="primary" onClick={onClose} disabled={busy} data-removal-close="">{t('common.close')}</Button>
        </>
    );
}

// Slice S3 fix round 1 (decision 9): the state a refused turn-off of the
// database tool carries (the panel's 409 with code and words), as its code
// and its words in the interface language; null for any other answer, or a
// state without words in that language (never a malformed sentence).
// Veritabanı aracının reddedilen kapatılması durumunu taşır; arayüz dilindeki cümlesi.
function carriedRefusal(error: ApiError | null, locale: string): { code: string; text: string } | null {
    const state = error?.state;
    if (!state || typeof state !== 'object') return null;
    const { code, words } = state as { code?: unknown; words?: unknown };
    if (typeof code !== 'string' || !code || !words || typeof words !== 'object') return null;
    const text = (words as Record<string, unknown>)[locale];
    return typeof text === 'string' && text !== '' ? { code, text } : null;
}

// The versions a runtime row's remove button can remove one at a time: the
// managed copies with their own unit (php8.4-fpm). Node's trees are removed
// from the versions list only.
// Satırın kaldır düğmesinin tek tek kaldırabileceği sürümler.
function removableVersions(service: ManagedService): string[] {
    if (service.kind !== 'runtime') return [];
    return (service.instances ?? []).filter((inst) => inst.managed && inst.unit).map((inst) => inst.version);
}

// "Which version do you want to remove?" (alpha.106): one choice per
// installed version with who uses it (the alpha.104 usage read), and the
// whole component, every version, set apart below. Choosing only continues
// to the removal's own dialog; nothing changes here.
// "Hangi sürüm kaldırılsın?": kurulu her sürüm için bir seçim ve kimin
// kullandığı; bileşenin tamamı ayrı, altta. Seçim yalnız sonraki pencereye geçer.
function RemoveWhichVersionDialog({ service, onCancel, onPickVersion, onPickAll }: {
    service: ManagedService;
    onCancel: () => void;
    onPickVersion: (version: string) => void;
    onPickAll: () => void;
}) {
    const { t } = useI18n();
    const name = componentName(service, t);
    const versions = removableVersions(service);
    const usage = service.id === 'php-fpm';
    const [tools, setTools] = useState<PHPToolsInfo | null>(null);
    useEffect(() => {
        if (!usage) return;
        const controller = typeof AbortController === 'undefined' ? null : new AbortController();
        void readPHPTools(controller?.signal).then((info) => { if (!controller?.signal.aborted) setTools(info); });
        return () => controller?.abort();
    }, [usage]);
    const toolName = (tool: string) => componentName({ id: PHP_TOOL_SERVICE_ID[tool as keyof typeof PHP_TOOL_SERVICE_ID] ?? tool, name: tool }, t);
    const choice = 'flex w-full flex-col items-start gap-0.5 rounded-lg border px-3 py-2 text-left transition-colors max-sm:min-h-11';
    return (
        <Dialog
            id="service-remove-which"
            icon={Trash2}
            title={t('services.removeWhich.title', { name })}
            description={t('services.removeWhich.description')}
            onDismiss={onCancel}
            actions={<Button variant="secondary" onClick={onCancel}>{t('common.cancel')}</Button>}
        >
            <ul className="space-y-2" data-remove-which="">
                {versions.map((version) => (
                    <li key={version}>
                        <button type="button" onClick={() => onPickVersion(version)} data-remove-which-version={version}
                            className={`${choice} border-border-strong bg-surface hover:bg-surface-2`}>
                            <span className="font-medium text-fg">{name} {version}</span>
                            {usage && (tools === null
                                ? <span className="text-xs text-fg-muted">{t('services.removeWhich.reading')}</span>
                                : <VersionUsage info={tools} version={version} toolName={toolName} />)}
                        </button>
                    </li>
                ))}
            </ul>
            <div className="mt-3 border-t border-border pt-3">
                <button type="button" onClick={onPickAll} data-remove-which-all=""
                    className={`${choice} border-danger/40 bg-surface hover:bg-danger/10`}>
                    <span className="font-medium text-danger">{t('services.removeWhich.all', { versions: versions.join(', ') })}</span>
                    <span className="text-xs text-fg-muted">{t('services.removeWhich.allHint', { name })}</span>
                </button>
            </div>
        </Dialog>
    );
}

// Themed uninstall confirmation — a destructive action, so it states plainly
// what will be purged and that dependent sites/mail may break. Removing a
// service is how the operator shrinks the attack surface back down.
// Temalı kaldırma onayı — yıkıcı bir eylem; ne purge edileceğini ve bağımlı
// site/postanın çalışmayabileceğini açıkça söyler. Bir servisi kaldırmak,
// operatörün saldırı yüzeyini geri küçültme yoludur.
function UninstallServiceDialog({
    service,
    busy,
    error,
    retryCleanup,
    cleanupAttempt,
    onCancel,
    onConfirm,
    nameOf,
    bundleNameOf,
    onRemoveComponent,
    progress = '',
}: {
    service: ManagedService;
    busy: boolean;
    error: ApiError | null;
    retryCleanup: boolean;
    cleanupAttempt: 'initial' | 'retry' | null;
    onCancel: () => void;
    onConfirm: (also: string[]) => void;
    nameOf: (id: string) => string;
    bundleNameOf: (id: string, nameCode: string) => string;
    onRemoveComponent?: (id: string) => void;
    /** alpha.123: the server-side removal's current step. */
    progress?: string;
}) {
    const { t, locale } = useI18n();
    // The leftovers cleanup has its own fixed list; only a removal reads
    // what it affects.
    const impact = useRemovalImpact(service.id, !retryCleanup);
    // Slice S3: what turning the database tool off does, in the entry's own words.
    const note = service.dbmanager?.removal_note?.[locale];
    const removalNote = typeof note === 'string' ? note : '';
    // alpha.118: the engine's own web admin tools, offered ticked; the owner may keep them.
    // Motorun kendi web yönetim araçları işaretli sunulur; sahip tutabilir.
    const plan = impact.read.state === 'known' ? impact.read.impact.plan : null;
    const companions = impact.read.state === 'known' ? impact.read.impact.companion_tools : [];
    const [keepTools, setKeepTools] = useState(false);
    // alpha.104: a removal the Panel would refuse is not offered; since
    // alpha.106 the dialog says so first, the button reads "Can't remove"
    // and Close is the action.
    // Panel'in reddedeceği kaldırma sunulmaz; pencere bunu önce söyler.
    const refused = !retryCleanup && (impact.read.state === 'refused' || (impact.read.state === 'known' && (removalRefused(impact.read.impact) || removalPlanRefused(plan, keepTools))));
    // alpha.123 (D-045): with a plan, the ticked list goes together on the
    // server; an older Panel keeps the alpha.118 companions.
    const together = plan ? plan.together : (keepTools ? [] : companions);
    // The title names what goes (alpha.106, owner's question "which version
    // would it remove?"): every installed version, or the one there is.
    // Başlık neyin gideceğini söyler: kurulu bütün sürümler ya da tek sürüm.
    const name = componentName(service, t);
    const versions = removableVersions(service);
    const subject = versions.length > 1 ? t('services.removal.subjectAll', { name, versions: versions.join(', ') })
        : versions.length === 1 ? `${name} ${versions[0]}` : name;
    // Slice S3 (decision f): the database tool is turned off, not uninstalled.
    // Veritabanı aracı kaldırılmaz, kapatılır.
    const carried = service.installed_evidence === 'carried';
    // Destructive: no silent exit — see the note on the version-removal dialog.
    // dismissible={false} takes the backdrop and Escape away together.
    // Yıkıcı: sessiz çıkış yok — sürüm kaldırma diyalogundaki nota bakın.
    return (
        <Dialog
            id="service-uninstall"
            tone="danger"
            icon={carried ? Power : Trash2}
            dismissible={false}
            busy={busy}
            title={retryCleanup
                ? t('services.cleanupWebmailTitle')
                : carried ? t('services.carried.turnOffTitle', { name: carriedName(service.id, name, t) })
                : versions.length > 1 ? t('services.removeSubjectTitle', { name: subject })
                : versions.length === 1 ? t('services.removeVersionTitle', { name, version: versions[0] })
                : t('services.uninstallTitle', { name })}
            description={componentDescription(service, t)}
            actions={refused ? <RefusedActions onClose={onCancel} busy={busy} /> : (
                <>
                    <Button variant="secondary" onClick={onCancel} disabled={busy}>{t('common.cancel')}</Button>
                    <Button variant="danger" onClick={() => onConfirm(together)} disabled={busy} icon={carried ? Power : Trash2}>
                        {busy
                            ? t(retryCleanup
                                ? (cleanupAttempt === 'retry' ? 'services.retryingWebmailCleanup' : 'services.cleaningWebmail')
                                : carried ? 'services.carried.turningOff' : 'services.uninstalling')
                            : t(retryCleanup
                                ? (error ? 'services.retryWebmailCleanup' : 'services.cleanupWebmail')
                                : carried ? 'services.carried.turnOff' : 'services.uninstall')}
                    </Button>
                </>
            )}
        >
                {!retryCleanup && (
                    <div className="mb-4">
                        <RemovalImpactSection
                            name={name}
                            subject={subject}
                            serviceId={service.id}
                            read={impact.read}
                            onRetry={impact.retry}
                            nameOf={nameOf}
                            bundleNameOf={bundleNameOf}
                            packages={service.id === 'roundcube' || service.installed_evidence === 'carried' ? [] : service.packages && service.packages.length > 0 ? service.packages : [service.id]}
                            removalNote={removalNote}
                            onRemoveComponent={onRemoveComponent}
                            keepTogether={keepTools}
                            onKeepTogether={setKeepTools}
                            busy={busy}
                        />
                        {busy && progress && <p className="mt-3 text-sm text-fg-muted" data-rmrule-progress="">{progress}</p>}
                        {!plan && companions.length > 0 && !refused && (
                            <label className="mt-3 flex items-start gap-2 text-sm text-fg" data-removal-companions={companions.join(' ')}>
                                <input type="checkbox" className="mt-1" checked={!keepTools} disabled={busy} onChange={(event) => setKeepTools(!event.target.checked)} />
                                <span>{t('services.removal.alsoTools', { name, tools: companions.map(nameOf).join(', ') })}</span>
                            </label>
                        )}
                    </div>
                )}
                {retryCleanup && (
                <div className="mb-4 rounded-lg border border-danger/30 bg-danger/5 p-3 text-sm text-fg-muted">
                    {/* Why this dialog is open, before what it removes. */}
                    <p className="mb-2 text-fg" data-webmail-cleanup-why="">
                        {t('services.cleanupWebmailWhy')}
                    </p>
                    <p className="mb-2">
                        {t('services.cleanupWebmailWarn')}
                    </p>
                    {/* The concrete list the cleanup removes, as the Agent
                        names them (cmd/agent/webmail_rpc.go,
                        webmail_files_linux.go; a test keeps them equal), and
                        what it never touches.
                        Temizliğin sildiği somut liste ve asla dokunmadığı şeyler. */}
                    {retryCleanup && (
                        <>
                            <ul className="mb-2 space-y-1.5" data-webmail-cleanup-list="">
                                {WEBMAIL_CLEANUP_PATHS.map(({ paths, key }) => (
                                    <li key={key} className="flex flex-col gap-0.5">
                                        {paths.map((path) => <span key={path} className="break-all font-mono text-xs text-fg">{path}</span>)}
                                        <span className="text-xs">{t(key)}</span>
                                    </li>
                                ))}
                            </ul>
                            <p data-webmail-cleanup-untouched=""><KeepWords text={t('services.cleanupWebmailUntouched')} /></p>
                        </>
                    )}
                </div>
                )}
                {/* A refusal shows its evidence HERE, where the decision is
                    made — who blocks, line by line (B3d).
                    Ret, kanıtını kararın verildiği yerde gösterir — kimin
                    engellediği, satır satır (B3d).
                    Slice S3 fix round 1 (decision 9): a refused turn-off of the
                    database tool says its own state's words in the interface
                    language, in place of the shared removal words. */}
                {carried && carriedRefusal(error, locale) ? (
                    <p role="alert" className="rounded-lg border border-danger/30 bg-danger/10 px-3 py-2.5 text-sm text-danger" data-dbm-refusal={carriedRefusal(error, locale)?.code}>
                        {carriedRefusal(error, locale)?.text}
                    </p>
                ) : <ErrorBanner error={error} />}
        </Dialog>
    );
}
