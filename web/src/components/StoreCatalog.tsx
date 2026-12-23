import { useMemo, useState } from 'react';
import {
    Activity,
    Archive,
    ArrowRight,
    Ban,
    Briefcase,
    Check,
    Clock3,
    Cloud,
    Container,
    ExternalLink,
    GitBranch,
    Key,
    Loader2,
    Lock,
    Mail,
    MailCheck,
    Network,
    Package,
    PackageOpen,
    RefreshCw,
    Search,
    Shield,
    ShieldAlert,
    ShieldCheck,
    Sparkles,
    type LucideIcon,
} from 'lucide-react';
import { Link } from '../router';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { Button, Card, inputClass } from './ui';
import { planText } from '../lib/readyPlans';

export type StoreItemState = 'available' | 'included' | 'coming_soon' | 'unsupported';
export type StoreEntitlementState = 'included' | 'owned' | 'not_owned' | 'suspended' | 'expired';
export type StoreItemAction =
    | 'acquire'
    | 'remove'
    | 'open_components'
    | 'manage_components'
    | 'open_domain_apps'
    | 'none';

export interface StoreItemView {
    id: string;
    name: string;
    description: string;
    category: string;
    vendor: string;
    icon: string;
    tags: string[];
    entitlementState: StoreEntitlementState;
    state: StoreItemState;
    stateReason?: string;
    // The server's typed reason (blocker_reason), when it sent one.
    blockerReason?: string;
    action: StoreItemAction;
    actionPath?: string;
}

export interface StoreSubscriptionView {
    id: number;
    name: string;
    owner: string;
}

// The one line above the cards while this server's component record is not
// known (6 Dec 2026): the check running, held by a change, done by the
// administrator (for everyone else), or failed with its reason and a retry.
// Bileşen kaydı bilinmezken kartların üstündeki tek satır.
export type StoreComponentCheck =
    | { kind: 'running' | 'held' | 'others' }
    | { kind: 'failed'; reason: string; onRetry: () => void };

const CHECK_KEYS = {
    running: 'addons.check.running',
    held: 'addons.check.held',
    others: 'addons.check.others',
} as const;

interface StoreCatalogProps {
    items: StoreItemView[];
    subscription: StoreSubscriptionView;
    busyItemIDs: ReadonlySet<string>;
    onAction: (item: StoreItemView) => void;
    componentCheck?: StoreComponentCheck | null;
    /** The reader is the server's administrator (the installer's card says the administrator's lines only to them). */
    administrator: boolean;
}

// "not_known" is the filter for offerings whose component state is not known
// yet; they are not in "Unsupported here", as their badge does not say it.
// "not_known": bileşen durumu henüz bilinmeyen ürünlerin süzgeci; rozetleri
// "desteklenmiyor" demediği için o süzgeçte değildir.
type StateFilter = 'all' | StoreItemState | 'not_known';

type StoreTranslate = (key: TranslationKey, vars?: Record<string, string | number>) => string;

const STORE_ICONS: Readonly<Record<string, LucideIcon>> = {
    activity: Activity,
    archive: Archive,
    ban: Ban,
    briefcase: Briefcase,
    cloud: Cloud,
    container: Container,
    'git-branch': GitBranch,
    key: Key,
    lock: Lock,
    mail: Mail,
    'mail-check': MailCheck,
    network: Network,
    'refresh-cw': RefreshCw,
    shield: Shield,
    'shield-alert': ShieldAlert,
    'shield-check': ShieldCheck,
    sparkles: Sparkles,
    wordpress: Package,
};

const STORE_CATEGORY_KEYS: Readonly<Partial<Record<string, TranslationKey>>> = {
    applications: 'addons.category.applications',
    automation: 'addons.category.automation',
    backup: 'addons.category.backup',
    containers: 'addons.category.containers',
    development: 'addons.category.development',
    dns: 'addons.category.dns',
    email: 'addons.category.email',
    monitoring: 'addons.category.monitoring',
    network: 'addons.category.network',
    security: 'addons.category.security',
};

export function StoreCatalog({ items, subscription, busyItemIDs, onAction, componentCheck, administrator }: StoreCatalogProps) {
    const { t, locale } = useI18n();
    const [query, setQuery] = useState('');
    const [category, setCategory] = useState('all');
    const [state, setState] = useState<StateFilter>('all');

    const categories = useMemo(
        () => Array.from(new Set(items.map((item) => item.category).filter(Boolean)))
            .sort((left, right) => categoryLabel(left, t)
                .localeCompare(categoryLabel(right, t), locale)),
        [items, locale, t],
    );
    const filteredItems = useMemo(() => {
        const normalizedQuery = query.trim().toLocaleLowerCase(locale === 'tr' ? 'tr-TR' : 'en-US');
        return items.filter((item) => {
            const haystack = [
                item.name,
                item.description,
                item.category,
                categoryLabel(item.category, t),
                item.vendor,
                ...item.tags,
            ].join(' ')
                .toLocaleLowerCase(locale === 'tr' ? 'tr-TR' : 'en-US');
            return (!normalizedQuery || haystack.includes(normalizedQuery)) &&
                (category === 'all' || item.category === category) &&
                matchesStateFilter(item, state);
        });
    }, [category, items, locale, query, state, t]);
    const hasFilters = query !== '' || category !== 'all' || state !== 'all';

    const clearFilters = () => {
        setQuery('');
        setCategory('all');
        setState('all');
    };

    return (
        <div className="space-y-4">
            <Card>
                <div className="flex flex-col gap-4 p-4 sm:p-5 lg:flex-row lg:items-center lg:justify-between">
                    <div className="min-w-0">
                        <div className="flex items-center gap-2 text-sm font-semibold text-fg">
                            <ShieldCheck className="h-4 w-4 text-primary" />
                            <span>{t('addons.subscriptionContext')}</span>
                        </div>
                        <p className="mt-1 truncate text-base font-semibold text-fg">{planText(subscription.name, t)}</p>
                        <p className="truncate text-xs text-fg-muted">{subscription.owner}</p>
                    </div>
                    <p className="max-w-2xl text-sm text-fg-muted">{t('addons.boundaryHint')}</p>
                </div>
            </Card>

            {componentCheck && (
                <div className="flex flex-wrap items-center gap-3 rounded-xl border border-border bg-surface px-4 py-3 text-sm text-fg-muted" role="status" aria-live="polite" data-store-check={componentCheck.kind}>
                    {componentCheck.kind === 'failed'
                        ? <ShieldAlert className="h-4 w-4 shrink-0 text-warning" />
                        : <Loader2 className="h-4 w-4 shrink-0 animate-spin text-primary" />}
                    <span className="min-w-0 flex-1">
                        {componentCheck.kind === 'failed'
                            ? t('addons.check.failed', { reason: componentCheck.reason })
                            : t(CHECK_KEYS[componentCheck.kind])}
                    </span>
                    {componentCheck.kind === 'failed' && (
                        <Button icon={RefreshCw} onClick={componentCheck.onRetry}>{t('addons.check.retry')}</Button>
                    )}
                </div>
            )}

            <Card>
                <div className="border-b border-border p-4 sm:p-5">
                    <div className="flex flex-col gap-3 xl:flex-row xl:items-end xl:justify-between">
                        <div>
                            <h2 className="text-base font-semibold text-fg">{t('addons.catalogTitle')}</h2>
                            <p className="mt-0.5 text-xs text-fg-muted">
                                {t('addons.resultCount', { shown: filteredItems.length, total: items.length })}
                            </p>
                        </div>
                        <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-[minmax(240px,1fr)_auto_auto]">
                            <label className="relative sm:col-span-2 xl:col-span-1">
                                <span className="sr-only">{t('addons.search')}</span>
                                <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-fg-subtle" />
                                <input
                                    type="search"
                                    value={query}
                                    onChange={(event) => setQuery(event.target.value)}
                                    placeholder={t('addons.searchPlaceholder')}
                                    className={`${inputClass} pl-9 field-full`}
                                />
                            </label>
                            <label>
                                <span className="sr-only">{t('addons.category')}</span>
                                <select value={category} onChange={(event) => setCategory(event.target.value)} className={`${inputClass} field-md`}>
                                    <option value="all">{t('addons.allCategories')}</option>
                                    {categories.map((itemCategory) => (
                                        <option key={itemCategory} value={itemCategory}>{categoryLabel(itemCategory, t)}</option>
                                    ))}
                                </select>
                            </label>
                            <label>
                                <span className="sr-only">{t('addons.status')}</span>
                                <select value={state} onChange={(event) => setState(event.target.value as StateFilter)} className={`${inputClass} field-md`}>
                                    <option value="all">{t('addons.allStatuses')}</option>
                                    <option value="available">{t('addons.state.available')}</option>
                                    <option value="included">{t('addons.state.included')}</option>
                                    <option value="coming_soon">{t('addons.state.comingSoon')}</option>
                                    <option value="not_known">{t('addons.state.notKnownYet')}</option>
                                    <option value="unsupported">{t('addons.state.unsupported')}</option>
                                </select>
                            </label>
                        </div>
                    </div>
                </div>

                {filteredItems.length === 0 ? (
                    <div className="flex flex-col items-center px-6 py-14 text-center">
                        <PackageOpen className="h-10 w-10 text-fg-subtle" />
                        <h3 className="mt-3 text-base font-semibold text-fg">
                            {hasFilters ? t('addons.noResults') : t('addons.empty')}
                        </h3>
                        <p className="mt-1 max-w-md text-sm text-fg-muted">
                            {hasFilters ? t('addons.noResultsHint') : t('addons.emptyHint')}
                        </p>
                        {hasFilters && (
                            <Button className="mt-4" onClick={clearFilters}>{t('addons.clearFilters')}</Button>
                        )}
                    </div>
                ) : (
                    <div className="grid grid-cols-1 gap-3 p-4 sm:p-5 md:grid-cols-2 2xl:grid-cols-3">
                        {filteredItems.map((item) => (
                            <StoreItemCard
                                key={item.id}
                                item={item}
                                subscription={planText(subscription.name, t)}
                                administrator={administrator}
                                busy={busyItemIDs.has(item.id)}
                                onAction={() => onAction(item)}
                            />
                        ))}
                    </div>
                )}
            </Card>
        </div>
    );
}

// The application installer's description as migration 023 seeded it, in
// English and in Turkish. It names a "Domain Apps" page that no longer exists,
// so the screen shows its own sentence instead; a description the
// administrator edited is shown as it is.
// 023'ün yazdığı açıklama ekranın kendi cümlesiyle değişir; yöneticinin yazdığı olduğu gibi kalır.
const APP_INSTALLER_SEED = new Set([
    'Grant a subscription access to the curated WordPress installer. Site deployment stays in Domain Apps.',
    'Bir aboneliğe seçilmiş WordPress kurucusuna erişim verir. Site kurulumu Alan Adı Uygulamaları bölümünde kalır.',
]);

// The application installer's card says for which subscription it is given,
// that the administrator installs on any site without it, and where
// applications are installed, with the domains list one click away.
// Kurucunun kartı: hangi aboneliğe verildiği, yöneticinin onsuz da kurduğu ve nerede kurulduğu.
// A reader who is not the administrator reads only the line about their own
// subscription and the way to the domains: "gives it here" and "installs on
// any site" are the administrator's (13 Dec 2026, review M5).
// Yönetici olmayan okur yalnız kendi aboneliğinin satırını ve alan adlarına yolu okur.
function AppInstallerLines({ item, subscription, administrator }: { item: StoreItemView; subscription: string; administrator: boolean }) {
    const { t } = useI18n();
    const access = item.entitlementState === 'owned' ? 'apps.store.given'
        : item.entitlementState === 'not_owned' ? 'apps.store.notGiven' : 'apps.store.notActive';
    return (
        <div className="mt-3 space-y-1.5 text-xs leading-5 text-fg-muted" data-store-app-installer={item.entitlementState}>
            <p className="text-fg">{t(access, { subscription })}</p>
            {administrator && <p>{t('apps.store.administrator')}</p>}
            <Link to="/domains" className="inline-flex items-center gap-1 font-medium text-primary underline underline-offset-2">
                {t('addons.action.openDomainApps')}<ArrowRight className="h-3.5 w-3.5" />
            </Link>
        </div>
    );
}

// The screen's sentence for a blocker that only the server's administrator
// lifts, by the server's code (cmd/panel store_backend.go buildStoreItem: a
// reader who is not the administrator gets admin_required).
const READER_BLOCKER_WORDS: Partial<Record<string, TranslationKey>> = {
    admin_required: 'apps.store.askProvider',
};

// The releases a reader cannot change by asking anybody: the installer's card
// then says nothing more than its badge (13 Dec 2026, review M5).
const NOTHING_TO_ASK = new Set(['coming_soon', 'retired']);

function StoreItemCard({ item, subscription, administrator, busy, onAction }: { item: StoreItemView; subscription: string; administrator: boolean; busy: boolean; onAction: () => void }) {
    const { t } = useI18n();
    const notKnown = componentStateNotKnown(item);
    const visual = stateVisual(notKnown ? 'not_known' : item.state);
    const appInstaller = item.id === 'app_installer';
    // The installer's card read by a customer or a reseller (review M5):
    // whatever the blocker, never the administrator's sentence and never a
    // button. Granted: the line about their subscription and the way to the
    // domains. Not granted: whom to ask, or nothing when nobody can give it.
    // Müşteri ya da bayinin okuduğu kurucu kartı: yönetici cümlesi ve düğme yok.
    const readerInstaller = appInstaller && !administrator;
    const readerGranted = readerInstaller && item.entitlementState === 'owned';
    // A card granted to the reader's subscription (a customer or a reseller):
    // the "Owned" badge says it; no disabled button and no sentence that only
    // the administrator changes entitlements (13 Dec 2026).
    // Okuyanın aboneliğine verilmiş kartta kapalı düğme ve yönetici cümlesi yok.
    const grantedToReader = item.entitlementState === 'owned' && item.blockerReason === 'admin_required';
    // A card not granted to the reader's subscription: no disabled button and
    // not the server's sentence, but the screen's own, chosen by the
    // blocker's code: who gives it and whom the reader asks (13 Dec 2026).
    // Okuyana verilmemiş kartta kapalı düğme yok; kimin verdiği ve kime
    // başvurulacağı ekranın kendi cümlesiyle söylenir.
    const readerWords = readerInstaller
        ? (readerGranted || NOTHING_TO_ASK.has(item.blockerReason ?? '') ? undefined : 'apps.store.askProvider')
        : item.entitlementState !== 'owned' && item.entitlementState !== 'included'
            ? READER_BLOCKER_WORDS[item.blockerReason ?? ''] : undefined;
    // The record-level sentence stands once above the cards (6 Dec 2026).
    const reason = readerWords ? t(readerWords) : componentRecordNotKnown(item) || grantedToReader || readerInstaller ? undefined : item.stateReason;
    const description = appInstaller && APP_INSTALLER_SEED.has(item.description) ? t('apps.store.description') : item.description;
    const StateIcon = visual.icon;
    const ProductIcon = storeProductIcon(item.icon);
    const entitlement = entitlementVisual(item.entitlementState);
    const EntitlementIcon = entitlement?.icon;
    const linkAction = item.action === 'open_components' ||
        item.action === 'manage_components' ||
        item.action === 'open_domain_apps';

    return (
        <article className="flex min-h-64 flex-col rounded-xl border border-border bg-surface-2/40 p-4 transition-colors hover:border-border-strong">
            <div className="flex items-start justify-between gap-3">
                <span className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-xl ${visual.iconClass}`}>
                    <ProductIcon className="h-5 w-5" />
                </span>
                <span className={`inline-flex items-center gap-1 rounded-full border px-2 py-1 text-xs font-semibold ${visual.badgeClass}`}>
                    <StateIcon className="h-3.5 w-3.5" />
                    {t(visual.labelKey)}
                </span>
            </div>
            <div className="mt-4 min-w-0 flex-1">
                <p className="text-xs font-semibold uppercase tracking-wide text-fg-subtle">
                    {categoryLabel(item.category, t)}
                </p>
                <h3 className="mt-1 text-base font-semibold text-fg">{item.name}</h3>
                {item.vendor && (
                    <p className="mt-0.5 text-xs text-fg-subtle">{t('addons.vendor', { vendor: item.vendor })}</p>
                )}
                {entitlement && EntitlementIcon && (
                    <span className={`mt-2 inline-flex items-center gap-1 rounded-full border px-2 py-1 text-xs font-semibold ${entitlement.badgeClass}`}>
                        <EntitlementIcon className="h-3.5 w-3.5" />
                        {t(entitlement.labelKey)}
                    </span>
                )}
                <p className="mt-1.5 line-clamp-3 text-sm leading-5 text-fg-muted">{description}</p>
                {/* Its lines are the administrator's ("gives it here"); a
                    reader it is not granted to reads the one sentence below. */}
                {appInstaller && (administrator || readerGranted) && <AppInstallerLines item={item} subscription={subscription} administrator={administrator} />}
                {reason && (
                    <p className="mt-3 rounded-lg border border-border bg-surface px-2.5 py-2 text-xs leading-5 text-fg-muted" data-store-reason={readerWords ? item.blockerReason || 'none' : undefined}>
                        {reason}
                    </p>
                )}
            </div>
            {/* A state not known yet has no button: the badge says it, and
                "Not supported on this server" would be a claim (6 Dec 2026).
                A card granted to the reader has nothing to press either, nor
                one that is not granted to the reader (13 Dec 2026). */}
            {grantedToReader || readerWords || readerInstaller || (notKnown && !(linkAction && item.actionPath) && item.action !== 'acquire' && item.action !== 'remove') ? null : <div className="mt-4 border-t border-border pt-3">
                {linkAction && item.actionPath ? (
                    <Link
                        to={item.actionPath}
                        className="inline-flex items-center gap-1.5 rounded-lg border border-border-strong bg-surface px-3 py-1.5 text-sm font-medium text-fg transition-colors hover:bg-surface-2"
                    >
                        {t(actionLabelKey(item.action))}
                        {item.action === 'open_domain_apps'
                            ? <ExternalLink className="h-4 w-4" />
                            : <ArrowRight className="h-4 w-4" />}
                    </Link>
                ) : item.action === 'acquire' || item.action === 'remove' ? (
                    <Button
                        variant={item.action === 'acquire' ? 'primary' : 'danger'}
                        disabled={busy}
                        icon={busy ? Loader2 : item.action === 'acquire' ? Check : Ban}
                        className={busy ? '[&_svg]:animate-spin' : ''}
                        onClick={onAction}
                    >
                        {busy ? t(item.action === 'acquire' ? 'addons.action.granting' : 'addons.action.removing') : t(actionLabelKey(item.action))}
                    </Button>
                ) : (
                    <Button disabled>{t(disabledActionLabelKey(item.state))}</Button>
                )}
            </div>}
        </article>
    );
}

// The server marks an offering "unsupported" also when it has no usable record
// of this server's components (blocker_reason component_state_*: none yet, older
// than 15 minutes, unreadable). Its sentence says a check runs; the badge must
// not say "not supported" for a state that is not known (browser batch 14,
// 2026-10-15).
// Bilesen kaydi yok, eski ya da okunamiyorsa durum bilinmiyordur; rozet
// "desteklenmiyor" demez.
export function componentStateNotKnown(item: Pick<StoreItemView, 'state' | 'blockerReason'>): boolean {
    return item.state === 'unsupported' && /^component_state_[a-z_]+$/.test(item.blockerReason ?? '');
}

// The whole record is missing, older than 15 minutes or unreadable: the page
// asks for the check and says so once above the cards (6 Dec 2026). A fresh
// record that does not name one component (component_state_unknown) keeps its
// card's own sentence.
// Kaydın tamamı yok, eski ya da okunamıyor: sayfa denetimi ister ve bunu
// kartların üstünde bir kez söyler.
export function componentRecordNotKnown(item: Pick<StoreItemView, 'state' | 'blockerReason'>): boolean {
    return item.state === 'unsupported' && /^component_state_(unavailable|stale|invalid)$/.test(item.blockerReason ?? '');
}

function matchesStateFilter(item: StoreItemView, filter: StateFilter): boolean {
    if (filter === 'all') return true;
    const notKnown = componentStateNotKnown(item);
    if (filter === 'not_known') return notKnown;
    if (filter === 'unsupported') return item.state === 'unsupported' && !notKnown;
    return item.state === filter;
}

function stateVisual(state: StoreItemState | 'not_known') {
    switch (state) {
    case 'not_known':
        return {
            icon: Clock3,
            labelKey: 'addons.state.notKnownYet' as const,
            iconClass: 'bg-surface-2 text-fg-subtle',
            badgeClass: 'border-border bg-surface text-fg-muted',
        };
    case 'included':
        return {
            icon: Check,
            labelKey: 'addons.state.included' as const,
            iconClass: 'bg-success/10 text-success',
            badgeClass: 'border-success/30 bg-success/10 text-success',
        };
    case 'coming_soon':
        return {
            icon: Clock3,
            labelKey: 'addons.state.comingSoon' as const,
            iconClass: 'bg-warning-mark/20 text-warning',
            badgeClass: 'border-warning-mark/50 bg-warning-mark/20 text-warning',
        };
    case 'unsupported':
        return {
            icon: Ban,
            labelKey: 'addons.state.unsupported' as const,
            iconClass: 'bg-surface-2 text-fg-subtle',
            badgeClass: 'border-border bg-surface text-fg-muted',
        };
    default:
        return {
            icon: PackageOpen,
            labelKey: 'addons.state.available' as const,
            iconClass: 'bg-primary/10 text-primary',
            badgeClass: 'border-primary/30 bg-primary/10 text-primary',
        };
    }
}

function storeProductIcon(value: string): LucideIcon {
    const normalized = value.trim().toLocaleLowerCase('en-US');
    return STORE_ICONS[normalized] ?? Package;
}

function categoryLabel(value: string, t: StoreTranslate): string {
    const key = STORE_CATEGORY_KEYS[value];
    return key ? t(key) : value;
}

function entitlementVisual(state: StoreEntitlementState) {
    switch (state) {
    case 'owned':
        return {
            icon: Check,
            labelKey: 'addons.entitlement.owned' as const,
            badgeClass: 'border-success/30 bg-success/10 text-success',
        };
    case 'expired':
        return {
            icon: Clock3,
            labelKey: 'addons.entitlement.expired' as const,
            badgeClass: 'border-warning-mark/50 bg-warning-mark/20 text-warning',
        };
    case 'suspended':
        return {
            icon: Ban,
            labelKey: 'addons.entitlement.suspended' as const,
            badgeClass: 'border-warning-mark/50 bg-warning-mark/20 text-warning',
        };
    default:
        return null;
    }
}

function actionLabelKey(action: StoreItemAction) {
    switch (action) {
    case 'acquire': return 'addons.action.grant' as const;
    case 'remove': return 'addons.action.remove' as const;
    case 'manage_components': return 'addons.action.manageComponents' as const;
    case 'open_domain_apps': return 'addons.action.openDomainApps' as const;
    default: return 'addons.action.openComponents' as const;
    }
}

function disabledActionLabelKey(state: StoreItemState) {
    if (state === 'coming_soon') return 'addons.action.comingSoon' as const;
    if (state === 'unsupported') return 'addons.action.unsupported' as const;
    if (state === 'included') return 'addons.action.included' as const;
    return 'addons.action.unavailable' as const;
}
