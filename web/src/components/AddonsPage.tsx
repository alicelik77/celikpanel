import { Suspense, lazy, useCallback, useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { Loader2, Package, RefreshCw, Settings2, ShoppingBag } from 'lucide-react';
import { useSearchParams } from '../router';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { apiErrorText, readApiError, type ApiError } from '../lib/apiError';
import { Button, Card, EmptyState, ErrorBanner, inputClass } from './ui';
import { PageHeader } from './PageHeader';
import { invalidate } from '../lib/remote';
import { hostBusyNow, STORED_RECORD_CHECK_URL } from '../lib/managedServices';
import { startVisibleReads } from '../lib/visibleReads';
import { useAuth } from '../auth/AuthContext';
import { StoreCatalogAdmin } from './StoreCatalogAdmin';
import { confirmAction } from '../lib/confirmAction';
import { planText } from '../lib/readyPlans';
// alpha.118: offering AI and automation apps, fetched with the catalogue tab.
const AdminServiceApps = lazy(() => import('./AdminServiceApps').then((module) => ({ default: module.AdminServiceApps })));
// alpha.119: offering uploaded programs, fetched with the catalogue tab too.
const AdminRuntimeApps = lazy(() => import('./AdminRuntimeApps').then((module) => ({ default: module.AdminRuntimeApps })));
import {
    StoreCatalog,
    componentRecordNotKnown,
    type StoreComponentCheck,
    type StoreEntitlementState,
    type StoreItemAction,
    type StoreItemState,
    type StoreItemView,
    type StoreSubscriptionView,
} from './StoreCatalog';

interface StorePrimaryAction {
    type?: string;
    path?: string;
    enabled?: boolean;
}

interface StoreMetadata {
    icon?: unknown;
    tags?: unknown;
}

interface StoreAPIItem {
    id?: string;
    category?: string;
    vendor?: string;
    name?: string;
    description?: string;
    state?: string;
    state_reason?: string;
    blocker_reason?: string;
    entitlement_state?: string;
    action?: string;
    action_path?: string;
    manage_path?: string;
    metadata?: StoreMetadata;
    primary_action?: StorePrimaryAction;
}

interface SubscriptionAPI {
    id?: number;
    name?: string;
    owner?: string;
}

const STORE_STATES = new Set<StoreItemState>(['available', 'included', 'coming_soon', 'unsupported']);
const STORE_ENTITLEMENT_STATES = new Set<StoreEntitlementState>([
    'included',
    'owned',
    'not_owned',
    'suspended',
    'expired',
]);
const STORE_ACTIONS = new Set<StoreItemAction>([
    'acquire',
    'remove',
    'open_components',
    'manage_components',
    'open_domain_apps',
    'none',
]);

// The Store asks for the component check itself (6 Dec 2026). The owner opened
// the Store after an update and every card said "not known yet" and "Not
// supported on this server"; the Store only reads the stored record, and
// nothing freshened it until the Dashboard or the Components page was opened.
// - Only the administrator asks (the check path is administrator-only); it
//   is the existing conditional check, so a record younger than five minutes
//   is answered from storage and every tab that asks shares one scan.
// - One check at a time in this tab, at most once per five minutes by itself
//   for the page, and only while the page is visible. After it the list is
//   read again quietly (the cards stay, no toast).
// - Held by a change (409): the list is read again every 20 seconds (reads
//   only); when the host is ready again and the state is still not known, the
//   check is asked once more. Held again after that, the line shows the
//   refusal and "Check again": at most one follow-up check per held check.
// - Failed: the line says why, who acts and offers "Check again"; nothing
//   repeats by itself.
// - Everyone else cannot ask: the list is read again every 20 seconds while
//   the page is visible, until the state is known.
// Mağaza bileşen denetimini kendisi ister: yalnız yönetici, koşullu denetim,
// sekmede tek denetim, sayfa başına kendiliğinden beş dakikada en çok bir kez,
// yalnız sayfa görünürken. Bir değişiklik tutuyorsa 20 saniyede bir yalnız
// okunur; başarısızsa neden, kim ve "Yeniden denetle" bir kez yazar.
const CHECK_WINDOW_MS = 5 * 60 * 1000;
const STORE_REREAD_MS = 20000;
const CHECK_HELD_CODES = new Set(['server_setup_busy', 'service_operation_busy']);
const STORE_READ_TIMERS = {
    setInterval: (callback: () => void, ms: number) => setInterval(callback, ms) as unknown as number,
    clearInterval: (id: number) => clearInterval(id),
};

type ComponentCheckOutcome = { kind: 'done' } | { kind: 'held' | 'failed'; error: ApiError };

let componentCheckInFlight: Promise<ComponentCheckOutcome> | null = null;

function askComponentCheck(): Promise<ComponentCheckOutcome> {
    if (componentCheckInFlight) return componentCheckInFlight;
    const pending = (async (): Promise<ComponentCheckOutcome> => {
        try {
            const response = await fetch(STORED_RECORD_CHECK_URL, { method: 'POST', cache: 'no-store' });
            if (response.ok) return { kind: 'done' };
            const refusal = await readApiError(response);
            const held = response.status === 409 && CHECK_HELD_CODES.has(refusal.code ?? '');
            return { kind: held ? 'held' : 'failed', error: refusal };
        } catch (cause) {
            return { kind: 'failed', error: cause instanceof TypeError ? { message: '' } : normalizeError(cause, '') };
        }
    })().finally(() => { componentCheckInFlight = null; });
    componentCheckInFlight = pending;
    return pending;
}

function pageHidden(): boolean {
    return typeof document !== 'undefined' && document.visibilityState === 'hidden';
}

export function AddonsPage() {
    const { t, locale } = useI18n();
    const { role } = useAuth();
    const isAdmin = role === 'admin';
    const [searchParams, setSearchParams] = useSearchParams();
    const [adminView, setAdminView] = useState<'store' | 'catalog'>(() => (
        isAdmin && searchParams.get('view') === 'catalog' ? 'catalog' : 'store'
    ));
    const [catalogDirty, setCatalogDirty] = useState(false);
    const [subscriptions, setSubscriptions] = useState<StoreSubscriptionView[]>([]);
    const [selected, setSelected] = useState<number | null>(null);
    const [items, setItems] = useState<StoreItemView[]>([]);
    const [loadedSubscriptionID, setLoadedSubscriptionID] = useState<number | null>(null);
    const [busyItemIDs, setBusyItemIDs] = useState<Set<string>>(new Set());
    const [loadingSubscriptions, setLoadingSubscriptions] = useState(true);
    const [loadingStore, setLoadingStore] = useState(false);
    const [subscriptionsError, setSubscriptionsError] = useState<ApiError | null>(null);
    const [storeError, setStoreError] = useState<ApiError | null>(null);
    const [actionError, setActionError] = useState<{ error: ApiError; sentence: 'addons.grantFailed' | 'addons.revokeFailed' } | null>(null);
    const storeRequestSequence = useRef(0);
    const selectedRef = useRef<number | null>(selected);
    selectedRef.current = selected;

    const loadSubscriptions = useCallback(async () => {
        setLoadingSubscriptions(true);
        setSubscriptionsError(null);
        try {
            const response = await fetch('/api/v1/subscriptions', { cache: 'no-store' });
            if (!response.ok) throw await readApiError(response);
            const payload = (await response.json()) as { subscriptions?: SubscriptionAPI[] };
            const list = normalizeSubscriptions(payload.subscriptions);
            setSubscriptions(list);
            setSelected((current) => list.some((subscription) => subscription.id === current)
                ? current
                : list[0]?.id ?? null);
        } catch (cause) {
            const error = normalizeError(cause, t('addons.loadFailed'));
            setSubscriptions([]);
            setSelected(null);
            setSubscriptionsError(error);
            showToast('error', apiErrorText(error, t, 'addons.loadFailed'));
        } finally {
            setLoadingSubscriptions(false);
        }
    }, [t]);

    // quiet: a read again by itself (the component check, its waits). The
    // cards stay while it reads, and a failed quiet read changes nothing on
    // screen: the next one tries again.
    // quiet: kendiliğinden yeniden okuma; kartlar kalır, başarısızsa ekran değişmez.
    const loadStore = useCallback(async (
        subscriptionID: number,
        signal?: AbortSignal,
        quiet = false,
    ): Promise<StoreItemView[] | null> => {
        const requestSequence = ++storeRequestSequence.current;
        if (!quiet) {
            setLoadingStore(true);
            setStoreError(null);
            setItems([]);
            setLoadedSubscriptionID(null);
        }
        try {
            const query = new URLSearchParams({
                subscription_id: String(subscriptionID),
                locale: locale === 'tr' ? 'tr' : 'en',
            });
            const response = await fetch(`/api/v1/store?${query.toString()}`, { cache: 'no-store', signal });
            if (!response.ok) throw await readApiError(response);
            const payload = (await response.json()) as { items?: StoreAPIItem[] };
            if (signal?.aborted || requestSequence !== storeRequestSequence.current) return null;
            const next = normalizeStoreItems(payload.items, t('addons.uncategorized'));
            setItems(next);
            setStoreError(null);
            setLoadedSubscriptionID(subscriptionID);
            return next;
        } catch (cause) {
            if (signal?.aborted || requestSequence !== storeRequestSequence.current) return null;
            if (quiet) return null;
            const error = normalizeError(cause, t('addons.loadFailed'));
            setItems([]);
            setLoadedSubscriptionID(null);
            setStoreError(error);
            showToast('error', apiErrorText(error, t, 'addons.loadFailed'));
            return null;
        } finally {
            if (!signal?.aborted && requestSequence === storeRequestSequence.current) {
                setLoadingStore(false);
            }
        }
    }, [locale, t]);

    // --- The component check (see askComponentCheck) ---------------------------
    const [componentCheck, setComponentCheck] = useState<'running' | 'held' | 'others' | { reason: string } | null>(null);
    const checkRunning = useRef(false);
    const lastCheckAt = useRef(0);
    const loadingStoreRef = useRef(loadingStore);
    loadingStoreRef.current = loadingStore;
    const recordUnknown = !loadingStore && loadedSubscriptionID != null && items.some(componentRecordNotKnown);

    const rereadQuietly = useCallback(() => {
        const subscriptionID = selectedRef.current;
        if (subscriptionID == null || loadingStoreRef.current) return Promise.resolve(null);
        return loadStore(subscriptionID, undefined, true);
    }, [loadStore]);

    // resumed: the one follow-up of a held check; held again, it says so with
    // "Check again" instead of waiting by itself once more.
    const runComponentCheck = useCallback(async (resumed = false) => {
        if (checkRunning.current) return;
        checkRunning.current = true;
        lastCheckAt.current = Date.now();
        setComponentCheck('running');
        try {
            const outcome = await askComponentCheck();
            if (outcome.kind === 'held' && !resumed) {
                setComponentCheck('held');
                return;
            }
            if (outcome.kind !== 'done') {
                const error = outcome.error.code ? outcome.error : { message: '' };
                setComponentCheck({ reason: apiErrorText(error, t, 'addons.check.noAnswer') });
                return;
            }
            const next = await rereadQuietly();
            setComponentCheck(next && !next.some(componentRecordNotKnown) ? null : { reason: t('addons.check.stillUnknown') });
        } finally {
            checkRunning.current = false;
        }
    }, [rereadQuietly, t]);

    // Decide once the list is read: nothing to say, the others' wait, or the
    // check (by itself at most once per five minutes, only while visible).
    useEffect(() => {
        if (loadingStore || loadedSubscriptionID == null) return;
        if (!recordUnknown) {
            if (!checkRunning.current) setComponentCheck(null);
            return;
        }
        if (!isAdmin) {
            setComponentCheck('others');
            return;
        }
        if (checkRunning.current || componentCheck) return;
        if (Date.now() - lastCheckAt.current < CHECK_WINDOW_MS) {
            setComponentCheck({ reason: t('addons.check.stillUnknown') });
            return;
        }
        if (!pageHidden()) {
            void runComponentCheck();
            return;
        }
        const onVisible = () => { if (!pageHidden()) void runComponentCheck(); };
        document.addEventListener('visibilitychange', onVisible);
        return () => document.removeEventListener('visibilitychange', onVisible);
    }, [componentCheck, isAdmin, loadedSubscriptionID, loadingStore, recordUnknown, runComponentCheck, t]);

    // The waits read the list again by themselves, reads only, every 20 s while
    // the page is visible. A held check is asked once more when the host is
    // ready again and the state is still not known.
    // Beklemeler listeyi 20 saniyede bir yalnız okur; sayfa gizliyken durur.
    const waiting = componentCheck === 'held' || componentCheck === 'others';
    useEffect(() => {
        if (!waiting) return;
        const held = componentCheck === 'held';
        return startVisibleReads(async () => {
            const next = await rereadQuietly();
            if (!held || !next || !next.some(componentRecordNotKnown)) return;
            if ((await hostBusyNow()) === false) void runComponentCheck(true);
        }, STORE_REREAD_MS, STORE_READ_TIMERS);
    }, [componentCheck, rereadQuietly, runComponentCheck, waiting]);

    const storeCheck: StoreComponentCheck | null = componentCheck == null
        ? null
        : typeof componentCheck === 'string'
            ? { kind: componentCheck }
            : { kind: 'failed', reason: componentCheck.reason, onRetry: () => void runComponentCheck() };

    useEffect(() => { void loadSubscriptions(); }, [loadSubscriptions]);

    useEffect(() => {
        if (selected == null) {
            storeRequestSequence.current++;
            setItems([]);
            setLoadedSubscriptionID(null);
            setLoadingStore(false);
            return;
        }
        const controller = new AbortController();
        void loadStore(selected, controller.signal);
        return () => controller.abort();
    }, [loadStore, selected]);

    const withoutItem = (current: Set<string>, id: string) => {
        const next = new Set(current);
        next.delete(id);
        return next;
    };
    const runStoreAction = async (item: StoreItemView) => {
        const targetSubscriptionID = loadedSubscriptionID;
        if (targetSubscriptionID == null || selected !== targetSubscriptionID || busyItemIDs.has(item.id)) return;
        if (item.action !== 'acquire' && item.action !== 'remove') return;
        const proceed = async () => {

            setBusyItemIDs((current) => new Set(current).add(item.id));
            setActionError(null);
            try {
                const basePath = `/api/v1/subscriptions/${targetSubscriptionID}/entitlements`;
                const response = item.action === 'acquire'
                    ? await fetch(basePath, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ product_id: item.id }),
                    })
                    : await fetch(`${basePath}/${encodeURIComponent(item.id)}`, { method: 'DELETE' });
                if (!response.ok) throw await readApiError(response);
                showToast('success', t(item.action === 'acquire' ? 'addons.granted' : 'addons.revoked'));
                invalidate('plans');
                if (selectedRef.current === targetSubscriptionID) {
                    await loadStore(targetSubscriptionID);
                }
            } catch (cause) {
                // A refused grant or revoke is not a Store that could not be read:
                // the list stays, and the refusal stands above it (owner feedback 2026-10-31).
                const error = cause instanceof TypeError ? { message: '' } : normalizeError(cause, '');
                const sentence = item.action === 'acquire' ? 'addons.grantFailed' : 'addons.revokeFailed';
                setActionError({ error, sentence }); // said once, in the banner (useRefusal)
            } finally {
                setBusyItemIDs((current) => withoutItem(current, item.id));
            }
        };
        if (!(item.action === 'remove')) {
            await proceed();
            return;
        }
        await confirmAction({ message: t('addons.confirmRemove', { name: item.name }), confirmLabel: t('common.remove'), tone: 'danger', action: proceed });
    };

    const selectedSubscription = subscriptions.find((subscription) => subscription.id === selected) ?? null;
    const changeAdminView = async (next: 'store' | 'catalog') => {
        if (next === adminView) return true;
        if (adminView === 'catalog' && catalogDirty && !(await confirmAction({ message: t('addons.admin.discardConfirm'), confirmLabel: t('addons.admin.discard'), tone: 'danger' }))) {
            return false;
        }
        setAdminView(next);
        const nextSearchParams = new URLSearchParams(searchParams);
        if (next === 'catalog') nextSearchParams.set('view', 'catalog');
        else nextSearchParams.delete('view');
        setSearchParams(nextSearchParams, { replace: true });
        return true;
    };
    const moveAdminTab = async (
        event: KeyboardEvent<HTMLButtonElement>,
        next: 'store' | 'catalog',
    ) => {
        if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight' &&
            event.key !== 'Home' && event.key !== 'End') return;
        event.preventDefault();
        const target = event.key === 'Home'
            ? 'store'
            : event.key === 'End'
                ? 'catalog'
                : next;
        if (!(await changeAdminView(target))) return;
        window.requestAnimationFrame(() => {
            document.getElementById(`addons-${target}-tab`)?.focus();
        });
    };

    return (
        <div className="p-4 sm:p-6 md:p-8">
            <PageHeader
                title={t('addons.title')}
                subtitle={t('addons.subtitle')}
                breadcrumb={[t('common.home'), t('addons.title')]}
                actions={adminView === 'store' && selected != null ? (
                    <Button
                        icon={RefreshCw}
                        disabled={loadingStore || busyItemIDs.size > 0}
                        onClick={() => void loadStore(selected)}
                    >
                        {t('addons.refresh')}
                    </Button>
                ) : undefined}
            />

            {isAdmin && (
                <Card className="mb-4">
                    <div className="flex flex-wrap gap-2 p-2" role="tablist" aria-label={t('addons.admin.viewLabel')}>
                        <button
                            id="addons-store-tab"
                            type="button"
                            role="tab"
                            aria-selected={adminView === 'store'}
                            aria-controls="addons-store-panel"
                            tabIndex={adminView === 'store' ? 0 : -1}
                            onKeyDown={(event) => moveAdminTab(event, 'catalog')}
                            onClick={() => { void changeAdminView('store'); }}
                            className={`inline-flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-semibold transition-colors ${adminView === 'store' ? 'bg-primary text-primary-fg' : 'text-fg-muted hover:bg-surface-2 hover:text-fg'}`}
                        >
                            <ShoppingBag className="h-4 w-4" />
                            {t('addons.admin.storeTab')}
                        </button>
                        <button
                            id="addons-catalog-tab"
                            type="button"
                            role="tab"
                            aria-selected={adminView === 'catalog'}
                            aria-controls="addons-catalog-panel"
                            tabIndex={adminView === 'catalog' ? 0 : -1}
                            onKeyDown={(event) => moveAdminTab(event, 'store')}
                            onClick={() => { void changeAdminView('catalog'); }}
                            className={`inline-flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-semibold transition-colors ${adminView === 'catalog' ? 'bg-primary text-primary-fg' : 'text-fg-muted hover:bg-surface-2 hover:text-fg'}`}
                        >
                            <Settings2 className="h-4 w-4" />
                            {t('addons.admin.catalogTab')}
                        </button>
                    </div>
                </Card>
            )}

            {isAdmin && adminView === 'catalog' ? (
                <div id="addons-catalog-panel" role="tabpanel" aria-labelledby="addons-catalog-tab">
                    <StoreCatalogAdmin onDirtyChange={setCatalogDirty} />
                    <div className="mt-6">
                        <Suspense fallback={null}><AdminServiceApps /></Suspense>
                    </div>
                    <div className="mt-6">
                        <Suspense fallback={null}><AdminRuntimeApps /></Suspense>
                    </div>
                </div>
            ) : loadingSubscriptions ? (
                <div id={isAdmin ? 'addons-store-panel' : undefined} role={isAdmin ? 'tabpanel' : undefined} aria-labelledby={isAdmin ? 'addons-store-tab' : undefined}>
                    <StoreLoading />
                </div>
            ) : subscriptionsError ? (
                <div id={isAdmin ? 'addons-store-panel' : undefined} role={isAdmin ? 'tabpanel' : undefined} aria-labelledby={isAdmin ? 'addons-store-tab' : undefined} className="space-y-4">
                    <ErrorBanner error={subscriptionsError} />
                    <EmptyState
                        icon={Package}
                        title={t('addons.loadFailed')}
                        action={<Button icon={RefreshCw} onClick={() => void loadSubscriptions()}>{t('addons.retry')}</Button>}
                    />
                </div>
            ) : subscriptions.length === 0 ? (
                <div id={isAdmin ? 'addons-store-panel' : undefined} role={isAdmin ? 'tabpanel' : undefined} aria-labelledby={isAdmin ? 'addons-store-tab' : undefined}>
                    <EmptyState icon={Package} title={t('addons.noSubs')} hint={t('addons.noSubsHint')} />
                </div>
            ) : (
                <div id={isAdmin ? 'addons-store-panel' : undefined} role={isAdmin ? 'tabpanel' : undefined} aria-labelledby={isAdmin ? 'addons-store-tab' : undefined} className="space-y-4">
                    <Card>
                        <div className="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between sm:p-5">
                            <label htmlFor="store-subscription" className="text-sm font-semibold text-fg">
                                {t('addons.subscription')}
                            </label>
                            <select
                                id="store-subscription"
                                value={selected ?? ''}
                                disabled={busyItemIDs.size > 0}
                                onChange={(event) => setSelected(Number(event.target.value))}
                                className={`${inputClass} field-lg`}
                            >
                                {subscriptions.map((subscription) => (
                                    <option key={subscription.id} value={subscription.id}>
                                        {planText(subscription.name, t)} — {subscription.owner}
                                    </option>
                                ))}
                            </select>
                        </div>
                    </Card>

                    <ErrorBanner error={storeError} />
                    <ErrorBanner error={actionError?.error ?? null} sentence={actionError?.sentence} />

                    {storeError && selectedSubscription ? (
                        <EmptyState
                            icon={Package}
                            title={t('addons.loadFailed')}
                            action={<Button icon={RefreshCw} onClick={() => void loadStore(selectedSubscription.id)}>{t('addons.retry')}</Button>}
                        />
                    ) : loadingStore || !selectedSubscription || loadedSubscriptionID !== selectedSubscription.id ? (
                        <StoreLoading />
                    ) : (
                        <StoreCatalog
                            items={items}
                            subscription={selectedSubscription}
                            busyItemIDs={busyItemIDs}
                            onAction={(item) => void runStoreAction(item)}
                            componentCheck={storeCheck}
                            administrator={isAdmin}
                        />
                    )}
                </div>
            )}
        </div>
    );
}

function StoreLoading() {
    const { t } = useI18n();
    return (
        <Card>
            <div className="flex min-h-64 flex-col items-center justify-center px-6 py-14 text-center" role="status" aria-live="polite">
                <Loader2 className="h-9 w-9 animate-spin text-primary" />
                <h2 className="mt-4 text-base font-semibold text-fg">{t('addons.loadingTitle')}</h2>
                <p className="mt-1 text-sm text-fg-muted">{t('addons.loadingHint')}</p>
            </div>
        </Card>
    );
}

function normalizeSubscriptions(values: SubscriptionAPI[] | undefined): StoreSubscriptionView[] {
    if (!Array.isArray(values)) return [];
    const seen = new Set<number>();
    return values.flatMap((value) => {
        if (!Number.isSafeInteger(value.id) || Number(value.id) <= 0 || seen.has(Number(value.id))) return [];
        seen.add(Number(value.id));
        return [{
            id: Number(value.id),
            name: value.name?.trim() || `#${value.id}`,
            owner: value.owner?.trim() || '',
        }];
    });
}

function normalizeStoreItems(values: StoreAPIItem[] | undefined, uncategorized: string): StoreItemView[] {
    if (!Array.isArray(values)) return [];
    const seen = new Set<string>();
    return values.flatMap((value) => {
        const id = value.id?.trim() || '';
        if (!id || seen.has(id)) return [];
        seen.add(id);

        const state = STORE_STATES.has(value.state as StoreItemState)
            ? value.state as StoreItemState
            : 'unsupported';
        const entitlementState = STORE_ENTITLEMENT_STATES.has(value.entitlement_state as StoreEntitlementState)
            ? value.entitlement_state as StoreEntitlementState
            : 'suspended';
        const rawAction = value.primary_action?.type || 'none';
        const action = STORE_ACTIONS.has(rawAction as StoreItemAction)
            ? rawAction as StoreItemAction
            : 'none';
        const actionEnabled = value.primary_action?.enabled === true;
        const linkAction = action === 'open_components' ||
            action === 'manage_components' ||
            action === 'open_domain_apps';
        const actionPath = actionEnabled && linkAction
            ? safePanelPath(value.primary_action?.path)
            : undefined;
        const rawTags = value.metadata?.tags;
        const tags = Array.isArray(rawTags)
            ? rawTags.flatMap((tag) => typeof tag === 'string' && tag.trim() ? [tag.trim()] : [])
            : [];

        return [{
            id,
            name: value.name?.trim() || id,
            description: value.description?.trim() || '',
            category: value.category?.trim() || uncategorized,
            vendor: typeof value.vendor === 'string' ? value.vendor.trim() : '',
            icon: typeof value.metadata?.icon === 'string' ? value.metadata.icon.trim() : '',
            tags,
            entitlementState,
            state,
            // The server's sentence only: its typed code is never shown as words (6 Dec 2026).
            stateReason: value.state_reason?.trim() || undefined,
            blockerReason: value.blocker_reason?.trim() || undefined,
            action: actionEnabled ? action : 'none',
            actionPath,
        }];
    });
}

function safePanelPath(value: string | undefined): string | undefined {
    if (!value || !value.startsWith('/') || value.startsWith('//') || /[\\\u0000-\u001f\u007f]/.test(value)) {
        return undefined;
    }

    const rawPath = value.split(/[?#]/, 1)[0];
    try {
        if (decodeURIComponent(value) !== value) return undefined;
        for (const segment of rawPath.split('/')) {
            const decoded = decodeURIComponent(segment);
            if (decoded === '.' || decoded === '..' || decoded.includes('/') || decoded.includes('\\') ||
                /[\u0000-\u001f\u007f]/.test(decoded)) {
                return undefined;
            }
        }
        const parsed = new URL(value, 'https://celikpanel.invalid');
        if (parsed.origin !== 'https://celikpanel.invalid') return undefined;
        return `${parsed.pathname}${parsed.search}${parsed.hash}`;
    } catch {
        return undefined;
    }
}

function normalizeError(cause: unknown, fallback: string): ApiError {
    if (cause && typeof cause === 'object' && 'message' in cause) return cause as ApiError;
    return { message: typeof cause === 'string' ? cause : fallback };
}
