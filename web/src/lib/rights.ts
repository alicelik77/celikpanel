import type { SiteStoppedItem } from '../i18n/siteLimitsLane';
import type { TranslationKey } from '../i18n/en';
import type { ServicePlan } from './api';
import { planText } from './readyPlans';
import type { ApiError } from './apiError';
import { readApiError, refusalText } from './apiError';
import type { OperationStep } from './confirmAction';
import { fixed } from './decimal.ts';

// Plans and rights (alpha.117, D-042, docs/PLANS-AND-RIGHTS.md). Every
// account's rights are Unlimited, bound to a plan, or Custom; a rights set is
// quantities, permissions (which jobs) and software (which component and
// version, by offering id). The server enforces every right; these screens
// only show and ask (P6). This module holds the addresses, the decoders and
// the pure helpers every rights screen shares, so the screens agree on names
// and on what is selectable.
//
// Planlar ve haklar: her hesabın hakları Sınırsız, bir plana bağlı ya da
// Özel'dir. Sunucu her hakkı uygular; ekranlar yalnız gösterir ve sorar. Bu
// modül adresleri, çözücüleri ve saf yardımcıları tutar.

export const RIGHTS_CATALOG_URL = '/api/v1/rights/catalog';
export const RIGHTS_NOTICES_URL = '/api/v1/rights/notices';
export const RESELLER_PLANS_URL = '/api/v1/reseller-plans';
export const OFFERED_URL = '/api/v1/offered-versions';
export const subscriptionRightsURL = (id: number) => `/api/v1/subscriptions/${id}/rights`;
export const subscriptionEndsAtURL = (id: number) => `/api/v1/subscriptions/${id}/ends-at`;
export const userRightsURL = (id: number) => `/api/v1/users/${id}/rights`;

/** The closed set of permissions, in the server's order (section 4.2). */
export const PERMISSION_IDS = [
    'dns_edit', 'dnssec', 'mail', 'databases', 'cron', 'file_manager', 'backups', 'ssl_acme', 'ssl_custom',
    'site_protect_redirects', 'site_proxy', 'app_installer', 'vpn', 'team_members', 'file_access', 'ssh',
    // alpha.118, in the server's order: own remote backup destinations, AI and
    // automation apps, then the site tools (rights_site_tools.go appends them).
    // alpha.119: uploaded programs and Python apps follow the AI apps (rights_model.go).
    // alpha.128: a site's PHP settings and version, additional nginx directives.
    'remote_backup_destinations', 'service_apps', 'program_apps', 'python_apps', 'php_settings', 'php_version', 'nginx_directives',
    'wordpress_tools', 'malware_scan',
    // alpha.128 (G15): the remote API (rights_remote_api.go), usable only
    // once the administrator turned it on for the server.
    'remote_api',
    // alpha.129: remote access to databases (rights_database_remote.go), an
    // opt-in permission like the nginx directives.
    'database_remote',
    // D-049: uploaded programs that compile code while they run
    // (runtime_apps_jit.go), open by default; Programs → Settings.
    'program_jit',
] as const;
export type PermissionId = (typeof PERMISSION_IDS)[number];

/**
 * The topic every permission is shown under (owner, 8 Nov 2026): the same
 * headings, in the same order, on every rights screen and in every language.
 * Inside a topic the permissions are sorted by their label in the reader's
 * language (permissionGroups). A permission a newer server sends that is not
 * listed here goes under "Other" at the end.
 * Her izin aynı başlık altında, her ekranda ve her dilde aynı sırada gösterilir.
 */
export const PERMISSION_TOPICS = ['dns', 'mail', 'databases', 'sites', 'files', 'apps', 'security', 'backups', 'account'] as const;
export type PermissionTopic = (typeof PERMISSION_TOPICS)[number] | 'other';

const PERMISSION_TOPIC: Record<string, PermissionTopic> = {
    dns_edit: 'dns', dnssec: 'dns',
    mail: 'mail',
    databases: 'databases', database_remote: 'databases',
    php_settings: 'sites', php_version: 'sites', nginx_directives: 'sites', site_proxy: 'sites', cron: 'sites',
    file_manager: 'files', file_access: 'files', ssh: 'files', site_protect_redirects: 'files',
    app_installer: 'apps', wordpress_tools: 'apps', service_apps: 'apps', program_apps: 'apps', python_apps: 'apps', program_jit: 'apps',
    ssl_acme: 'security', ssl_custom: 'security', malware_scan: 'security', vpn: 'security',
    backups: 'backups', remote_backup_destinations: 'backups',
    team_members: 'account', remote_api: 'account',
};

export const permissionTopic = (id: string): PermissionTopic => PERMISSION_TOPIC[id] ?? 'other';

/** A topic heading's translation key. */
export const permissionTopicKey = (topic: PermissionTopic): TranslationKey => `rights.topic.${topic}` as TranslationKey;

/** The label of a permission in the reader's language (the id when a newer server sends one without words). */
export function permissionLabel(id: string, t: T): string {
    const key = `rights.perm.${id}` as TranslationKey;
    const text = t(key);
    return text === key ? id : text;
}

/**
 * Permissions under their topics: topics in the fixed order, each sorted by
 * label with the reader's language's own rules (Intl.Collator: in Turkish
 * ç after c, ğ after g, ı before i, ö after o, ş after s, ü after u). Empty
 * topics are left out. One helper for every rights screen.
 */
export function permissionGroups(ids: readonly string[], t: T, locale: string): { topic: PermissionTopic; ids: string[] }[] {
    const collator = new Intl.Collator(locale, { sensitivity: 'base', numeric: true });
    const order: PermissionTopic[] = [...PERMISSION_TOPICS, 'other'];
    return order
        .map((topic) => ({
            topic,
            ids: ids
                .filter((id) => permissionTopic(id) === topic)
                .map((id) => ({ id, label: permissionLabel(id, t) }))
                .sort((a, b) => collator.compare(a.label, b.label) || a.id.localeCompare(b.id))
                .map((entry) => entry.id),
        }))
        .filter((group) => group.ids.length > 0);
}

/** Every permission the server lists, then any the screen knows it did not send. */
export function permissionIdsOf(view: { permissions: { id: string }[] }): string[] {
    const ids = view.permissions.map((item) => item.id);
    return [...ids, ...PERMISSION_IDS.filter((id) => !ids.includes(id))];
}

/** Offered in Catalog management with its risk summary, never in the Offered tab. */
export function offeredInCatalog(id: string): boolean {
    return id === 'runtime:program' || /^component:python:3\.\d+$/.test(id);
}

// The applications of the app installer (offered in Users, Offered); every
// other "app:" item is an AI and automation app (Catalog management).
const INSTALLER_APPS = new Set(['wordpress', 'prestashop', 'nextcloud', 'drupal', 'joomla', 'mediawiki', 'phpbb']);

/**
 * Why the administrator cannot give an item, as the key of the sentence that
 * names the screen where it is offered (alpha.130: one hint per kind).
 */
export function notOfferedKey(item: string, grantor: RightsView): TranslationKey {
    if (offeredInCatalog(item) || (item.startsWith('app:') && !INSTALLER_APPS.has(item.slice(4)))) return 'rights.notOfferedCatalog';
    if (grantor.software.some((entry) => entry.id === item && entry.withdrawn)) return 'rights.notOfferedWithdrawn';
    return 'rights.notOffered';
}

/**
 * The state of one item of the offered layer as the server answered it
 * (`item` of PUT /api/v1/offered-versions), or from the catalogue read again;
 * undefined when neither says.
 */
export function offeredStateIn(answer: unknown, item: string): boolean | undefined {
    if (!isRecord(answer) || !isRecord(answer.item) || answer.item.id !== item || typeof answer.item.offered !== 'boolean') return undefined;
    return answer.item.offered;
}

export function offeredStateOf(view: RightsView, item: string): boolean | undefined {
    const permission = item.startsWith('permission:') ? item.slice('permission:'.length) : null;
    const found = permission !== null ? view.permissions.find((entry) => entry.id === permission) : view.software.find((entry) => entry.id === item);
    return found?.granted;
}

/** What a save of offers did: what was saved, what was not (with a refusal's own fix), and whether an answer was lost. */
export interface OffersApplied {
    saved: string[];
    failed: { text: string; fix?: ApiError }[];
    lost: boolean;
}

/**
 * Sends changes of what is offered one by one (one audited request each),
 * then reads the list again (`reread` answers each item's state as the server
 * now holds it; the caller also tells every chooser, plan and account screen
 * to read again). With a progress window (`report`) every item is a step.
 * Shared by the Offered tab's permissions and software (PlanRights.tsx) and
 * its applications (OfferedAppsSection.tsx), alpha.132.
 */
export async function applyOffers(entries: [string, boolean][], { t, nameOf, reread, report }: {
    t: T;
    nameOf: (id: string) => string;
    reread: () => Promise<(id: string) => boolean | undefined>;
    report?: { steps: (steps: OperationStep[]) => void };
}): Promise<OffersApplied> {
    const steps: OperationStep[] = [
        ...entries.map(([id, offered]): OperationStep => ({ id, label: t(offered ? 'rights.offered.stepOffer' : 'rights.offered.stepHide', { name: nameOf(id) }), state: 'pending' })),
        { id: 'read', label: t('rights.offered.stepRead'), state: 'pending' },
    ];
    const step = (at: number, next: Partial<OperationStep>) => {
        steps[at] = { ...steps[at], ...next };
        report?.steps(steps.map((item) => ({ ...item })));
    };
    const saved: string[] = [];
    const failed: OffersApplied['failed'] = [];
    let lost = false;
    const notSaved = (at: number, id: string, reason: string, fix?: ApiError) => {
        failed.push({ text: t('rights.offered.notSaved', { what: nameOf(id), reason }), fix: fix?.action ? fix : undefined });
        step(at, { state: 'failed', note: reason });
    };
    const still = (at: number, id: string, offered: boolean) => {
        const text = t(offered ? 'rights.offered.stillHidden' : 'rights.offered.stillOffered', { name: nameOf(id) });
        failed.push({ text });
        step(at, { state: 'failed', note: text });
    };
    const done = (at: number, id: string) => {
        saved.push(nameOf(id));
        step(at, { state: 'done' });
    };
    const unsure: [number, string, boolean][] = [];
    for (const [at, [id, offered]] of entries.entries()) {
        step(at, { state: 'running', since: Date.now() });
        const result = await sendRights(OFFERED_URL, 'PUT', { offering_id: id, offered });
        if (result.kind === 'lost') {
            lost = true;
            notSaved(at, id, t('common.resultUnknown'));
        } else if (result.kind === 'refused') {
            notSaved(at, id, refusalText(result.error, t, 'rights.offered.failed'), result.error);
        } else {
            // The answer names the item's state now; an older answer
            // without it is checked against the list read again below.
            const now = offeredStateIn(result.body, id);
            if (now === undefined) unsure.push([at, id, offered]);
            else if (now !== offered) still(at, id, offered);
            else done(at, id);
        }
    }
    const read = steps.length - 1;
    step(read, { state: 'running', since: Date.now() });
    const stateOf = await reread();
    step(read, { state: 'done' });
    for (const [at, id, offered] of unsure) {
        const now = stateOf(id);
        if (now === undefined) {
            lost = true;
            notSaved(at, id, t('common.resultUnknown'));
        } else if (now !== offered) still(at, id, offered);
        else done(at, id);
    }
    return { saved, failed, lost };
}

export type RightsState = 'unlimited' | 'plan' | 'custom';

export interface RightsPayload {
    all_permissions: boolean;
    all_software: boolean;
    /** A ready plan nobody has saved yet: everything offered except the items of `except`, worked out by the server when it is read. */
    ready?: boolean;
    except?: string[];
    permissions: string[];
    software: string[];
}

export interface RightsItem {
    id: string;
    name?: string;
    granted: boolean;
    /** Which layer closes it: administrator, reseller, subscription or add_on. */
    refused_by?: string;
    grantor?: string;
    /** alpha.130: a PHP or Node.js version withdrawn for security. */
    withdrawn?: boolean;
    /** alpha.130: the server switch of this permission is off (the remote API). */
    server_off?: boolean;
}

export interface RightsView {
    subscription_id: number;
    state: RightsState;
    plan_id?: number;
    plan_name?: string;
    unrestricted: boolean;
    own: RightsPayload;
    permissions: RightsItem[];
    software: RightsItem[];
    installed_unknown?: boolean;
    /** alpha.130: the subscription's reseller, when it has one. */
    reseller_name?: string;
}

export interface Limits {
    max_domains: number;
    max_databases: number;
    max_email_accounts: number;
    disk_quota_mb: number;
    /** Monthly website traffic in MB (alpha.118, D-044); 0 is unlimited. */
    traffic_quota_mb: number;
}

export interface PoolNumbers extends Limits {
    max_customers: number;
}

export interface PoolUsage {
    customers: number;
    domains: number;
    databases: number;
    mailboxes: number;
    disk_used_bytes: number;
    /** The tree's website traffic this month (alpha.118). */
    traffic_month_bytes: number;
}

export interface SubscriptionRights extends RightsView {
    limits: Limits;
    /** The end date (UTC, "YYYY-MM-DD ..."), or null: it never ends (K7). */
    ends_at: string | null;
}

export interface ResellerRights {
    role: 'reseller';
    rights: RightsView;
    pool: PoolNumbers | null;
    used: PoolUsage;
    over_limit: string[];
}

export interface CustomerRightsList {
    role: 'customer';
    subscriptions: { id: number; name: string; state: string; plan_name?: string }[];
}

export interface InUseLine {
    item: string;
    count: number;
    what: string;
}

export interface RightsPreview {
    from: string;
    from_plan_name?: string;
    to: string;
    to_plan_name?: string;
    leaves_plan: boolean;
    added: string[];
    removed: string[];
    in_use: InUseLine[];
    /** The quantity limits change (limits_from and limits_to differ; alpha.169 lab F12). */
    limits_changed?: boolean;
    over_limit: string[];
    outside_grantor: string[];
    installed_unknown?: boolean;
    subscriptions?: number;
    /** alpha.128: lowered limits of site settings and the sites above them. */
    ceilings_lowered?: string[];
    sites_above?: string[];
    sites_above_count?: number;
    sites_unread?: boolean;
    /** S4 R2a: sites whose programs use more now than a lowered site limit (stopped at once when saved). */
    sites_stopped?: string[];
    sites_stopped_count?: number;
    /** S4 R2a second fix round: names that list; a save sends it back (confirm_stopped). */
    stopped_token?: string;
    /** alpha.149: the same sites as values, worded by the page (i18n/siteLimitsLane.ts). */
    sites_stopped_items?: SiteStoppedItem[];
    message: string;
}

export interface ResellerPlan extends PoolNumbers {
    id: number;
    name: string;
    rights?: RightsPayload;
    resellers?: number;
    /** alpha.128 */
    ceilings?: Record<string, number>;
    overselling?: string;
}

export interface RightsNotice {
    id: number;
    kind: string;
    user_id: number;
    username: string;
    subject: string;
    detail: string;
    created_at: string;
}

const isRecord = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v);
const strings = (v: unknown): string[] => (Array.isArray(v) ? v.filter((item): item is string => typeof item === 'string') : []);
const num = (v: unknown): number => (typeof v === 'number' && Number.isFinite(v) ? v : 0);

function decodePayload(raw: unknown): RightsPayload {
    if (!isRecord(raw)) throw new Error('shape');
    return {
        all_permissions: raw.all_permissions === true,
        all_software: raw.all_software === true,
        permissions: strings(raw.permissions),
        software: strings(raw.software),
        ...(raw.ready === true ? { ready: true, except: strings(raw.except) } : {}),
    };
}

function decodeItems(raw: unknown): RightsItem[] {
    if (raw === null) return [];
    if (!Array.isArray(raw)) throw new Error('shape');
    return raw.map((item) => {
        if (!isRecord(item) || typeof item.id !== 'string' || typeof item.granted !== 'boolean') throw new Error('shape');
        return item as unknown as RightsItem;
    });
}

function decodeState(raw: unknown): RightsState {
    if (raw === 'unlimited' || raw === 'plan' || raw === 'custom') return raw;
    throw new Error('shape');
}

export function decodeRightsView(raw: unknown): RightsView {
    if (!isRecord(raw)) throw new Error('shape');
    return {
        subscription_id: num(raw.subscription_id),
        state: decodeState(raw.state),
        plan_id: typeof raw.plan_id === 'number' ? raw.plan_id : undefined,
        plan_name: typeof raw.plan_name === 'string' && raw.plan_name ? raw.plan_name : undefined,
        unrestricted: raw.unrestricted === true,
        own: decodePayload(raw.own),
        permissions: decodeItems(raw.permissions),
        software: decodeItems(raw.software),
        installed_unknown: raw.installed_unknown === true || undefined,
        reseller_name: typeof raw.reseller_name === 'string' && raw.reseller_name ? raw.reseller_name : undefined,
    };
}

function decodeLimits(raw: unknown): Limits {
    if (!isRecord(raw)) throw new Error('shape');
    return {
        max_domains: num(raw.max_domains),
        max_databases: num(raw.max_databases),
        max_email_accounts: num(raw.max_email_accounts),
        disk_quota_mb: num(raw.disk_quota_mb),
        traffic_quota_mb: num(raw.traffic_quota_mb),
    };
}

function decodePool(raw: unknown): PoolNumbers {
    if (!isRecord(raw)) throw new Error('shape');
    return { ...decodeLimits(raw), max_customers: num(raw.max_customers) };
}

/** GET /api/v1/rights/catalog: what the reader may choose or hand out. */
export function decodeCatalog(raw: unknown): RightsView {
    if (!isRecord(raw)) throw new Error('shape');
    return decodeRightsView(raw.rights);
}

/** GET /api/v1/subscriptions/{id}/rights. */
export function decodeSubscriptionRights(raw: unknown): SubscriptionRights {
    if (!isRecord(raw)) throw new Error('shape');
    const lifecycle = isRecord(raw.lifecycle) ? raw.lifecycle : {};
    const endsAt = typeof lifecycle.ends_at === 'string' && lifecycle.ends_at !== '' ? lifecycle.ends_at : null;
    return { ...decodeRightsView(raw), limits: decodeLimits(raw.limits), ends_at: endsAt };
}

export function decodePoolUsage(raw: unknown): PoolUsage {
    if (!isRecord(raw)) throw new Error('shape');
    return {
        customers: num(raw.customers),
        domains: num(raw.domains),
        databases: num(raw.databases),
        mailboxes: num(raw.mailboxes),
        disk_used_bytes: num(raw.disk_used_bytes),
        traffic_month_bytes: num(raw.traffic_month_bytes),
    };
}

/** GET /api/v1/users/{id}/rights: a reseller's state, or a customer's subscriptions. */
export function decodeUserRights(raw: unknown): ResellerRights | CustomerRightsList {
    if (!isRecord(raw)) throw new Error('shape');
    if (raw.role === 'customer') {
        if (!Array.isArray(raw.subscriptions) && raw.subscriptions !== null) throw new Error('shape');
        const subscriptions = (raw.subscriptions ?? []) as unknown[];
        return {
            role: 'customer',
            subscriptions: subscriptions.map((entry) => {
                if (!isRecord(entry) || typeof entry.id !== 'number') throw new Error('shape');
                return {
                    id: entry.id,
                    name: typeof entry.name === 'string' ? entry.name : '',
                    state: typeof entry.state === 'string' ? entry.state : '',
                    plan_name: typeof entry.plan_name === 'string' && entry.plan_name ? entry.plan_name : undefined,
                };
            }),
        };
    }
    if (raw.role !== 'reseller') throw new Error('shape');
    return {
        role: 'reseller',
        rights: decodeRightsView(raw.rights),
        pool: raw.pool === null || raw.pool === undefined ? null : decodePool(raw.pool),
        used: decodePoolUsage(raw.used),
        over_limit: strings(raw.over_limit),
    };
}

export function decodePreview(raw: unknown): RightsPreview {
    if (!isRecord(raw)) throw new Error('shape');
    const inUse = Array.isArray(raw.in_use) ? raw.in_use : [];
    return {
        from: typeof raw.from === 'string' ? raw.from : '',
        from_plan_name: typeof raw.from_plan_name === 'string' && raw.from_plan_name ? raw.from_plan_name : undefined,
        to: typeof raw.to === 'string' ? raw.to : '',
        to_plan_name: typeof raw.to_plan_name === 'string' && raw.to_plan_name ? raw.to_plan_name : undefined,
        leaves_plan: raw.leaves_plan === true,
        added: strings(raw.added),
        removed: strings(raw.removed),
        in_use: inUse.filter(isRecord).map((line) => ({ item: String(line.item ?? ''), count: num(line.count), what: String(line.what ?? '') })),
        over_limit: strings(raw.over_limit),
        outside_grantor: strings(raw.outside_grantor),
        limits_changed: JSON.stringify(raw.limits_from ?? null) !== JSON.stringify(raw.limits_to ?? null) || undefined,
        installed_unknown: raw.installed_unknown === true || undefined,
        subscriptions: typeof raw.subscriptions === 'number' ? raw.subscriptions : undefined,
        ceilings_lowered: Array.isArray(raw.ceilings_lowered) ? strings(raw.ceilings_lowered) : undefined,
        sites_above: Array.isArray(raw.sites_above) ? strings(raw.sites_above) : undefined,
        sites_above_count: typeof raw.sites_above_count === 'number' ? raw.sites_above_count : undefined,
        sites_stopped: Array.isArray(raw.sites_stopped) ? strings(raw.sites_stopped) : undefined,
        sites_stopped_count: typeof raw.sites_stopped_count === 'number' ? raw.sites_stopped_count : undefined,
        stopped_token: typeof raw.stopped_token === 'string' ? raw.stopped_token : undefined,
        // Checked where it is worded (i18n/siteLimitsLane.ts); this module is on the boot path.
        sites_stopped_items: raw.sites_stopped_items as SiteStoppedItem[] | undefined,
        sites_unread: raw.sites_unread === true || undefined,
        message: typeof raw.message === 'string' ? raw.message : '',
    };
}

export interface ResellerPlansAnswer {
    plans: ResellerPlan[];
    builtin: { key: string; name: string; kind: string }[];
}

export function decodeResellerPlans(raw: unknown): ResellerPlansAnswer {
    if (!isRecord(raw) || (!Array.isArray(raw.plans) && raw.plans !== null)) throw new Error('shape');
    const plans = ((raw.plans ?? []) as unknown[]).map((entry) => {
        if (!isRecord(entry) || typeof entry.id !== 'number' || typeof entry.name !== 'string') throw new Error('shape');
        return {
            ...decodePool(entry),
            id: entry.id,
            name: entry.name,
            rights: isRecord(entry.rights) ? decodePayload(entry.rights) : undefined,
            resellers: num(entry.resellers),
            ceilings: isRecord(entry.ceilings) ? (entry.ceilings as Record<string, number>) : undefined,
            overselling: typeof entry.overselling === 'string' ? entry.overselling : undefined,
        };
    });
    const builtin = Array.isArray(raw.builtin) ? raw.builtin.filter(isRecord).map((b) => ({ key: String(b.key ?? ''), name: String(b.name ?? ''), kind: String(b.kind ?? '') })) : [];
    return { plans, builtin };
}

export function decodeNotices(raw: unknown): RightsNotice[] {
    if (!isRecord(raw) || (!Array.isArray(raw.notices) && raw.notices !== null)) throw new Error('shape');
    return ((raw.notices ?? []) as unknown[]).map((entry) => {
        if (!isRecord(entry) || typeof entry.id !== 'number' || typeof entry.kind !== 'string') throw new Error('shape');
        return {
            id: entry.id,
            kind: entry.kind,
            user_id: num(entry.user_id),
            username: typeof entry.username === 'string' ? entry.username : '',
            subject: typeof entry.subject === 'string' ? entry.subject : '',
            detail: typeof entry.detail === 'string' ? entry.detail : '',
            created_at: typeof entry.created_at === 'string' ? entry.created_at : '',
        };
    });
}

/** The administrator's hidden items (offering ids and "permission:<id>"). */
export function decodeHiddenOfferings(raw: unknown): string[] {
    if (!isRecord(raw)) throw new Error('shape');
    return strings(raw.hidden_offerings);
}

// ---- names ------------------------------------------------------------------

const COMPONENT_NAMES: Record<string, string> = {
    'php-fpm': 'PHP',
    node: 'Node.js',
    mariadb: 'MariaDB',
    mysql: 'MySQL',
    postgresql: 'PostgreSQL',
    roundcube: 'Roundcube',
    redis: 'Redis',
    memcached: 'Memcached',
    python: 'Python',
};

// What an account can actually choose (owner report 6 Nov 2026): the server
// lists every installed component as an offering, but only these are asked
// for by any screen of an account - PHP and Node.js versions, the database
// engines, Python, the free certificate authorities, the applications and
// uploaded programs. Server internals (nginx, BIND, Postfix, Dovecot, certbot,
// cron, nftables, Rspamd, Roundcube…) are nothing a customer chooses, so a
// plan never shows them and a summary never counts them. A saved plan that
// names one keeps it: the editor only hides it, and sends it back unchanged.
// Bir hesabın gerçekten seçebildiği yazılımlar; sunucu iç bileşenleri planda
// gösterilmez ve sayılmaz, kayıtlı plandaki hâli olduğu gibi korunur.
const CHOOSABLE_COMPONENTS = new Set(['php-fpm', 'node', 'mariadb', 'postgresql', 'python']);

export function choosableSoftware(id: string): boolean {
    const [kind, name] = id.split(':');
    if (kind === 'component') return CHOOSABLE_COMPONENTS.has(name);
    if (kind === 'integration') return name === 'acme';
    return kind === 'app' || kind === 'extension' || id === 'runtime:program';
}

/** A software item in words; uploaded programs are a phrase, not a product. */
export function softwareLabel(id: string, t: Say): string {
    return id === 'runtime:program' ? t('rights.software.program') : softwareName(id);
}

const ACME_NAMES: Record<string, string> = {
    letsencrypt: 'Let’s Encrypt',
    zerossl: 'ZeroSSL',
    buypass: 'Buypass',
    google: 'Google Trust Services',
};

/** A software item's name: product names stay as they are in every language. */
export function softwareName(id: string): string {
    const parts = id.split(':');
    if (parts[0] === 'component') {
        const base = COMPONENT_NAMES[parts[1]] ?? parts[1];
        return parts[2] ? `${base} ${parts[2]}` : base;
    }
    if (parts[0] === 'integration' && parts[1] === 'acme') return ACME_NAMES[parts[2]] ?? parts[2];
    if (parts[0] === 'extension') return parts[3] ? `${parts[2]} (${parts[1]})` : (parts[2] ?? id);
    if (parts[0] === 'app') return APP_NAMES[parts[1]] ?? parts[1];
    return id;
}

// The catalog applications (alpha.118): product names, the same in every language.
const APP_NAMES: Record<string, string> = {
    wordpress: 'WordPress', prestashop: 'PrestaShop', nextcloud: 'Nextcloud', drupal: 'Drupal',
    joomla: 'Joomla', mediawiki: 'MediaWiki', phpbb: 'phpBB',
    // AI and automation apps (service apps) share the namespace.
    n8n: 'n8n', 'open-webui': 'Open WebUI',
};

/** The group a software item is shown under. */
export function softwareGroup(id: string): string {
    const parts = id.split(':');
    if (parts[0] === 'component') return `component:${parts[1]}`;
    if (parts[0] === 'integration') return `integration:${parts[1]}`;
    return parts[0] ?? id;
}

/** A group's heading: a product name, or a word the caller translates. */
export function softwareGroupName(group: string): { product?: string; key?: 'acme' | 'extension' | 'app' | 'runtime' } {
    const [kind, name] = group.split(':');
    if (kind === 'component') return { product: COMPONENT_NAMES[name] ?? name };
    if (kind === 'integration' && name === 'acme') return { key: 'acme' };
    if (kind === 'app') return { key: 'app' };
    if (kind === 'runtime') return { key: 'runtime' };
    return { key: 'extension' };
}

/** The translation key of a group heading that is a word. */
export function softwareGroupKey(key: 'acme' | 'extension' | 'app' | 'runtime' | undefined): TranslationKey {
    return key === 'acme' ? 'rights.group.acme' : key === 'app' ? 'rights.group.app' : key === 'runtime' ? 'rights.group.runtime' : 'rights.group.extension';
}

const versionParts = (id: string) => (id.split(':')[2] ?? '').split('.').map((part) => Number(part) || 0);

/** Choosable software items grouped by component, newest version first within a group. */
export function groupSoftware<T extends { id: string }>(items: T[]): { group: string; items: T[] }[] {
    const groups = new Map<string, T[]>();
    for (const item of items) {
        if (!choosableSoftware(item.id)) continue;
        const group = softwareGroup(item.id);
        groups.set(group, [...(groups.get(group) ?? []), item]);
    }
    const order = (group: string) => {
        const known = ['component:php-fpm', 'component:node', 'component:mariadb', 'component:postgresql', 'integration:acme'];
        const at = known.indexOf(group);
        return at === -1 ? known.length : at;
    };
    return [...groups.entries()]
        .sort(([a], [b]) => order(a) - order(b) || a.localeCompare(b))
        .map(([group, list]) => ({
            group,
            items: [...list].sort((a, b) => {
                const [x, y] = [versionParts(a.id), versionParts(b.id)];
                for (let i = 0; i < Math.max(x.length, y.length); i++) {
                    if ((y[i] ?? 0) !== (x[i] ?? 0)) return (y[i] ?? 0) - (x[i] ?? 0);
                }
                return a.id.localeCompare(b.id);
            }),
        }));
}

export const permissionOf = (item: string): string | null => (item.startsWith('permission:') ? item.slice('permission:'.length) : null);

type T = (key: TranslationKey, vars?: Record<string, string | number>) => string;

/** One rights item in words: a permission by its plain label, software by its name. */
export function itemLabel(item: string, t: T): string {
    const permission = permissionOf(item);
    if (permission !== null) {
        const key = `rights.perm.${permission}` as TranslationKey;
        const text = t(key);
        return text === key ? permission : text;
    }
    return softwareLabel(item, t);
}

/** The state as every screen names it: Unlimited, Plan: <name>, or Custom. */
export function stateName(state: string, planName: string | undefined, t: T, reseller = false): string {
    if (state === 'unlimited') return t(reseller ? 'rights.state.unlimitedReseller' : 'rights.state.unlimited');
    if (state === 'plan' || state.startsWith('plan:')) return t('rights.state.plan', { name: planText(planName, t) });
    return t('rights.state.custom');
}

// ---- the set being edited ---------------------------------------------------

export interface RightsSelection {
    permissions: string[];
    software: string[];
}

/**
 * What a set opens, as a selection over the grantor's catalogue: an "everything
 * offered" part selects every item the grantor may give, a ready plan's rule
 * the same without its exceptions.
 */
export function selectionOf(own: RightsPayload, grantor: RightsView): RightsSelection {
    const grantable = (items: RightsItem[]) => items.filter((item) => item.granted).map((item) => item.id);
    if (own.ready) {
        const except = new Set(own.except ?? []);
        return {
            permissions: [...new Set([...grantable(grantor.permissions).filter((id) => !except.has(`permission:${id}`)), ...own.permissions])],
            software: [...new Set([...grantable(grantor.software).filter((id) => !except.has(id)), ...own.software])],
        };
    }
    return {
        permissions: own.all_permissions ? grantable(grantor.permissions) : [...own.permissions],
        software: own.all_software ? grantable(grantor.software) : [...own.software],
    };
}

/** The payload a selection is saved as: items chosen one by one. */
export function payloadOf(selection: RightsSelection): RightsPayload {
    return {
        all_permissions: false,
        all_software: false,
        permissions: PERMISSION_IDS.filter((id) => selection.permissions.includes(id)),
        software: [...new Set(selection.software)].sort(),
    };
}

/** Whether the grantor may hand out an item now (only these are selectable). */
export function grantable(grantor: RightsView, kind: 'permissions' | 'software', id: string): boolean {
    return grantor.unrestricted || grantor[kind].some((item) => item.id === id && item.granted);
}

/** Items of a selection the grantor may not hand out (kept visible, not selectable). */
export function outsideGrantor(selection: RightsSelection, grantor: RightsView): string[] {
    return [
        ...selection.permissions.filter((id) => !grantable(grantor, 'permissions', id)).map((id) => `permission:${id}`),
        ...selection.software.filter((id) => !grantable(grantor, 'software', id)),
    ];
}

export function toggle(list: string[], id: string, on: boolean): string[] {
    return on ? (list.includes(id) ? list : [...list, id]) : list.filter((item) => item !== id);
}

/** 0 is unlimited; a negative or broken number is 0. */
export function quantity(text: string): number {
    const n = Number.parseInt(text, 10);
    return Number.isFinite(n) && n > 0 ? n : 0;
}

// ---- notices ----------------------------------------------------------------

export const MIGRATION_NOTICE = 'unlimited_after_migration';
export const POOL_NOTICES = ['reseller_pool_80', 'reseller_pool_100'];
/** alpha.118 (D-044): traffic is measured now; every traffic limit started as unlimited. */
export const TRAFFIC_MEASURED_NOTICE = 'traffic_measured';

// ---- sending a change ---------------------------------------------------------

export type SendResult =
    | { kind: 'done'; body: unknown }
    | { kind: 'refused'; error: ApiError; preview: RightsPreview | null; status: number }
    | { kind: 'lost' };

/**
 * Sends one change. A refusal keeps its preview when the server sent one (a
 * confirmation the server asks for); an answer that did not arrive is "lost":
 * it is not known whether the change was made, and nothing is sent again.
 */
export async function sendRights(url: string, method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', body?: unknown): Promise<SendResult> {
    let res: Response;
    try {
        res = await fetch(url, {
            method,
            headers: { 'Content-Type': 'application/json' },
            body: body === undefined ? undefined : JSON.stringify(body),
        });
    } catch {
        return { kind: 'lost' };
    }
    if (!res.ok) {
        let text = '';
        try {
            text = await res.text();
        } catch {
            text = '';
        }
        let preview: RightsPreview | null = null;
        try {
            const parsed = JSON.parse(text) as { preview?: unknown };
            if (parsed && isRecord(parsed.preview)) preview = decodePreview(parsed.preview);
        } catch {
            preview = null;
        }
        const error = await readApiError(new Response(text, { status: res.status }));
        return { kind: 'refused', error, preview, status: res.status };
    }
    let answer: unknown = null;
    try {
        answer = await res.json();
    } catch {
        // The change was made (2xx); only its answer could not be read.
        answer = null;
    }
    return { kind: 'done', body: answer };
}

// ---- numbers, plans and the account form (pure; the screens share them) -----

/** The numbers of a set: a subscription's limits, or a reseller's pool with customers. */
export type Numbers = PoolNumbers;

type Say = T;

export const NO_LIMITS: Numbers = { max_customers: 0, max_domains: 0, max_databases: 0, max_email_accounts: 0, disk_quota_mb: 0, traffic_quota_mb: 0 };

/** A limit in words: the number, or "Unlimited". */
export function limitWords(n: number, t: Say, unit = ''): string {
    if (n <= 0) return t('rights.unlimitedShort');
    if (unit === 'MB') return n >= 1024 ? `${fixed(n / 1024, n % 1024 === 0 ? 0 : 1)} GB` : `${n} MB`;
    return String(n);
}

const QTY_KINDS: Record<string, TranslationKey> = {
    domains: 'rights.qty.domains',
    databases: 'rights.qty.databases',
    mailboxes: 'rights.qty.mailboxes',
    'email accounts': 'rights.qty.mailboxes',
    disk: 'rights.qty.disk',
    traffic: 'rights.qty.traffic',
    customers: 'rights.qty.customers',
};

/**
 * A line the server wrote about usage above a limit ("domains: 5 in use, limit
 * 3", with an account in front of it) in the reader's words. A line in any
 * other form is shown as the server wrote it.
 */
export function overLimitText(line: string, t: Say): string {
    const match = /^(?:(.*?) - |reseller #(\d+) )?(domains|databases|mailboxes|disk|traffic|customers): (\d+)( MB)? in use, (?:limit|pool) (\d+)( MB)?$/.exec(line.trim());
    if (!match) return line;
    const [, account, reseller, kind, used, usedUnit, limit] = match;
    const what = t(QTY_KINDS[kind]);
    const unit = usedUnit ? ' MB' : '';
    const sentence = t('rights.over.line', { what, used: used + unit, limit: limit + unit });
    if (account) return t('rights.over.account', { account, sentence });
    if (reseller) return t('rights.over.reseller', { id: reseller, sentence });
    return sentence;
}

const IN_USE_WHAT: Record<string, TranslationKey> = {
    sites: 'rights.inUse.sites',
    databases: 'rights.inUse.databases',
    mailboxes: 'rights.inUse.mailboxes',
    'VPN devices': 'rights.inUse.vpn',
};

export function inUseText(line: InUseLine, t: Say): string {
    const what = IN_USE_WHAT[line.what];
    return t('rights.inUse.line', {
        item: itemLabel(line.item, t),
        used: what ? t(what, { n: line.count }) : `${line.count} ${line.what}`,
    });
}


/** A short summary of a set's permission and software parts. */
export function rightsSummary(rights: RightsPayload | undefined, t: Say): string {
    if (!rights) return t('rights.summary.everything');
    if (rights.ready) return t('ready.summary');
    if (rights.all_permissions && rights.all_software) return t('rights.summary.everything');
    const permissions = rights.all_permissions ? t('rights.summary.allPermissions') : t('rights.summary.permissions', { n: rights.permissions.length });
    const software = rights.all_software ? t('rights.summary.allSoftware') : t('rights.summary.software', { n: rights.software.filter(choosableSoftware).length });
    return `${permissions} · ${software}`;
}

export type PlanKind = 'customer' | 'reseller';

export interface EditedPlan {
    id: number;
    name: string;
    numbers: Numbers;
    bandwidth: number;
    /** The plan's own set as stored, to tell an untouched "everything offered" apart. */
    rights?: ServicePlan['rights'];
    /** alpha.128: limits of site settings, overuse policy, notice levels, overselling. */
    ceilings?: Record<string, number>;
    overuse_policy?: string;
    notify_percent_disk?: number;
    notify_percent_traffic?: number;
    overselling?: string;
}

/** A new plan starts with modest limits; 0 is unlimited. */
export const NEW_PLAN: EditedPlan = {
    id: 0,
    name: '',
    numbers: { max_customers: 0, max_domains: 5, max_databases: 10, max_email_accounts: 50, disk_quota_mb: 10240, traffic_quota_mb: 0 },
    bandwidth: 0,
};

/** A new reseller plan starts with the numbers of the ready plan "Reseller Standard". */
export const NEW_RESELLER_PLAN: EditedPlan = {
    id: 0,
    name: '',
    numbers: { max_customers: 25, max_domains: 50, max_databases: 100, max_email_accounts: 250, disk_quota_mb: 102400, traffic_quota_mb: 0 },
    bandwidth: 0,
};

export function editedFromCustomerPlan(plan: ServicePlan): EditedPlan {
    return {
        id: plan.id,
        name: plan.name,
        numbers: { max_customers: 0, max_domains: plan.max_domains, max_databases: plan.max_databases, max_email_accounts: plan.max_email_accounts, disk_quota_mb: plan.disk_quota_mb, traffic_quota_mb: plan.bandwidth_quota_mb ?? 0 },
        bandwidth: plan.bandwidth_quota_mb ?? 0,
        rights: plan.rights,
        ceilings: plan.ceilings,
        overuse_policy: plan.overuse_policy,
        notify_percent_disk: plan.notify_percent_disk,
        notify_percent_traffic: plan.notify_percent_traffic,
    };
}

export function editedFromResellerPlan(plan: ResellerPlan): EditedPlan {
    return {
        id: plan.id,
        name: plan.name,
        numbers: { max_customers: plan.max_customers, max_domains: plan.max_domains, max_databases: plan.max_databases, max_email_accounts: plan.max_email_accounts, disk_quota_mb: plan.disk_quota_mb, traffic_quota_mb: plan.traffic_quota_mb ?? 0 },
        bandwidth: 0,
        rights: plan.rights,
        ceilings: plan.ceilings,
        overselling: plan.overselling,
    };
}

/** The body a plan is saved with. Rights go only when they were chosen. */
export function planBody(kind: PlanKind, plan: EditedPlan, selection: RightsSelection | null, flags: { narrowing?: boolean; overUsage?: boolean; stoppedToken?: string } = {}): Record<string, unknown> {
    const { max_customers, traffic_quota_mb, ...limits } = plan.numbers;
    // A customer plan keeps its traffic limit in bandwidth_quota_mb (D-044).
    const body: Record<string, unknown> = kind === 'reseller'
        ? { name: plan.name.trim(), max_customers, ...limits, traffic_quota_mb }
        : { name: plan.name.trim(), ...limits, bandwidth_quota_mb: traffic_quota_mb };
    if (selection) body.rights = payloadOf(selection);
    // alpha.128: sent when the form holds them (a list read before has them).
    if (plan.ceilings) body.ceilings = plan.ceilings;
    if (kind === 'customer') {
        if (plan.overuse_policy) body.overuse_policy = plan.overuse_policy;
        if (plan.notify_percent_disk) body.notify_percent_disk = plan.notify_percent_disk;
        if (plan.notify_percent_traffic) body.notify_percent_traffic = plan.notify_percent_traffic;
    } else if (plan.overselling) {
        body.overselling = plan.overselling;
    }
    if (flags.narrowing) body.confirm_narrowing = true;
    // The list of sites a lowered site limit stops that the save confirms (the server refuses another).
    if (flags.narrowing && flags.stoppedToken) body.confirm_stopped = flags.stoppedToken;
    if (flags.overUsage && kind === 'customer') body.accept_over_usage = true;
    return body;
}

/** The plans an account may be given: global ones, and its reseller's own. */
export function assignablePlans(plans: ServicePlan[], user: { parent_id?: number }, isAdmin: boolean): ServicePlan[] {
    return plans.filter((plan) => plan.owner_id === undefined || plan.owner_id === null || (!isAdmin ? true : plan.owner_id === user.parent_id));
}

export interface NewAccountRights {
    state: RightsState;
    planID: number;
    selection: RightsSelection;
    numbers: Numbers;
}

export const UNLIMITED_CHOICE: NewAccountRights = { state: 'unlimited', planID: 0, selection: { permissions: [], software: [] }, numbers: NO_LIMITS };

/** The `rights` of POST /api/v1/users. */
export function newAccountRightsBody(choice: NewAccountRights, role: string): Record<string, unknown> {
    if (choice.state === 'unlimited') return { state: 'unlimited' };
    if (choice.state === 'plan') return { state: 'plan', plan_id: choice.planID };
    const { max_customers, ...limits } = choice.numbers;
    return { state: 'custom', rights: payloadOf(choice.selection), quantities: role === 'reseller' ? { ...limits, max_customers } : limits };
}

/** What still keeps Create off in the Rights section, in its own words. */
export function newAccountRightsMissing(choice: NewAccountRights, t: Say): string[] {
    return choice.state === 'plan' && choice.planID <= 0 ? [t('rights.choosePlan')] : [];
}

