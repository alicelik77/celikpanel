import { useCallback, useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { AlertTriangle, Copy, Plus, Power, RefreshCw, Server, Trash2 } from 'lucide-react';
import { showToast } from './Toast';
import { useNavigate } from '../router';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { formatDate, formatDateTime } from '../lib/dateFormat';
import { useAuth } from '../auth/AuthContext';
import { readApiError, refusalText, type ApiError } from '../lib/apiError';
import { Button, Checking, ErrorBanner, ResultUnknown, Spinner, inputClass } from './ui';
import { useLostAnswer } from '../lib/lostAnswer';
import { invalidate } from '../lib/remote';
import { useRefusal } from '../lib/useRefusal';
import { OnceOnlyNotice, resultNotKept } from './OnceOnlyNotice';
import { PageHeader } from './PageHeader';
import { HelpButton } from './HelpDrawer';
import { VPNDeviceWindow, type IssuedDevice } from './VPNDeviceWindow';
import { confirmAction, type OperationReport, type OperationStep } from '../lib/confirmAction';
import { vpnReachShown } from '../lib/vpnReach';
import { vpnRight, type Entitlement, type VPNRight } from '../lib/vpnRight';
import { planText } from '../lib/readyPlans';
import { fixed } from '../lib/decimal.ts';

interface VPNStatus {
    installed: boolean;
    configured: boolean;
    running: boolean;
    server_public_key?: string;
    port?: number;
    endpoint?: string;
    sync?: { in_sync: boolean };
    policy?: { network: string; listen_protocol: string; listen_port: number };
    // The VPN's filter now: "on" only when the running VPN and its
    // configuration both hold it (absent from an earlier panel).
    forward_filter?: string;
}

interface VPNPeer {
    id: number;
    subscription_id?: number;
    subscription?: string;
    name: string;
    last_handshake: number;
    rx_bytes: number;
    tx_bytes: number;
    desired_state: 'active' | 'revoked';
    sync_state: 'pending' | 'applied' | 'error';
    sync_error?: string;
}

interface Subscription {
    id: number;
    name: string;
    owner?: string;
}

/** A subscription a device can be added to, and its VPN right. */
interface Holder extends Subscription {
    right: VPNRight;
}

type AddStep = 'right' | 'check' | 'device';
const ADD_STEPS: Record<AddStep, TranslationKey> = {
    right: 'vpn.step.right',
    check: 'vpn.step.check',
    device: 'vpn.step.device',
};

const JSON_POST = { method: 'POST', cache: 'no-store', headers: { 'Content-Type': 'application/json' } } as const;

function asApiError(error: unknown): ApiError {
    return error && typeof error === 'object' && 'message' in error && !(error instanceof Error)
        ? error as ApiError
        : { message: '' };
}

function fmtBytes(value: number): string {
    if (value < 1024) return `${value} B`;
    if (value < 1024 * 1024) return `${fixed(value / 1024, 1)} KB`;
    if (value < 1024 * 1024 * 1024) return `${fixed(value / (1024 * 1024), 1)} MB`;
    return `${fixed(value / (1024 * 1024 * 1024), 2)} GB`;
}

async function apiJSON<T>(input: RequestInfo | URL, init?: RequestInit): Promise<T> {
    const response = await fetch(input, { cache: 'no-store', ...init });
    if (!response.ok) {
        throw await readApiError(response);
    }
    return await response.json() as T;
}

const readPeers = () => apiJSON<{ peers?: VPNPeer[] }>('/api/v1/vpn/peers').then((payload) => payload.peers ?? []);

// The server's three reasons for a device change that was not carried out
// (vpnPublicSyncError); any other is said without a reason.
const SYNC_REASONS: Record<string, TranslationKey> = {
    'VPN synchronization timed out': 'vpn.reason.timeout',
    'VPN synchronization service is unavailable': 'vpn.reason.unavailable',
};

function Tag({ tone, children }: { tone: 'success' | 'warning' | 'danger' | 'neutral'; children: ReactNode }) {
    const classes = {
        success: 'bg-success/10 text-success',
        warning: 'bg-warning-mark/20 text-warning',
        danger: 'bg-danger/10 text-danger',
        neutral: 'bg-surface-2 text-fg-muted',
    }[tone];
    return <span className={`inline-flex items-center whitespace-nowrap rounded-full px-2.5 py-0.5 text-xs font-semibold ${classes}`}>{children}</span>;
}

/** What stands in the way, at the top of the page, with its one button. */
function Blocked({ text, action }: { text: string; action?: ReactNode }) {
    return (
        <section data-vpn-blocked="" className="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-warning-mark/60 bg-warning-mark/10 p-5">
            <AlertTriangle className="h-5 w-5 shrink-0 text-warning" aria-hidden="true" />
            <p className="min-w-0 max-w-[75ch] flex-1 basis-56 text-sm leading-relaxed text-fg">{text}</p>
            {action}
        </section>
    );
}

// VPNPage: one page (owner, 26 Dec 2026). The VPN's state, one thing to do
// (add a device by its name), the devices, and the technical details, closed.
// Paths, ports and commands stay the server's.
//
// VPNPage: tek sayfa. VPN'in durumu, tek iş (adıyla cihaz eklemek), cihazlar ve
// kapalı duran teknik ayrıntılar.
export function VPNPage() {
    const { role, user } = useAuth();
    // Anyone but an administrator is offered this page only when the server
    // says so (/auth/me): WireGuard installed and the VPN add-on present.
    // Yönetici dışında kimseye bu sayfa, sunucu öyle dediğinde sunulur
    // (/auth/me): WireGuard kurulu ve VPN eklentisi var.
    if (role !== 'admin' && user?.features?.vpn !== true) {
        return <VPNNotOffered />;
    }
    return <VPNPageBody />;
}

// One plain sentence for a person who has no VPN here; there is nothing for
// them to install or fix.
// Burada VPN'i olmayan kişiye tek düz cümle; kurulacak ya da düzeltilecek bir
// şey yoktur.
function VPNNotOffered() {
    const { t } = useI18n();
    return (
        <div className="p-4 sm:p-6 md:p-8">
            <PageHeader title={t('vpn.title')} />
            <p className="text-sm text-fg-muted">{t('vpn.notOffered')}</p>
        </div>
    );
}

function VPNPageBody() {
    const { t, locale } = useI18n();
    const navigate = useNavigate();
    const { role, user } = useAuth();
    const isAdmin = role === 'admin';
    const own = user?.username;
    const [status, setStatus] = useState<VPNStatus | null>(null);
    const [peers, setPeers] = useState<VPNPeer[]>([]);
    const [subscriptions, setSubscriptions] = useState<Subscription[]>([]);
    const [holders, setHolders] = useState<Holder[]>([]);
    const [selectedID, setSelectedID] = useState<number | null>(null);
    const [loading, setLoading] = useState(true);
    const [loadError, setLoadError] = useState<ApiError | null>(null);
    const [busyAction, setBusyAction] = useState<string | null>(null);
    // Which part of adding a device is running, for the line under the form.
    const [step, setStep] = useState<AddStep | null>(null);
    const [newName, setNewName] = useState('');
    const [nameMissing, setNameMissing] = useState(false);
    const [rightGiven, setRightGiven] = useState(false);
    const [issued, setIssued] = useState<IssuedDevice | null>(null);
    const nameField = useRef<HTMLInputElement>(null);
    // A second press before the page is drawn again must add nothing.
    // Sayfa yeniden çizilmeden gelen ikinci basış hiçbir şey eklemez.
    const adding = useRef(false);
    const addRefusal = useRefusal();
    const serverRefusal = useRefusal();

    const load = useCallback(async () => {
        setLoadError(null);
        try {
            const [server, listed, subscriptionPayload] = await Promise.all([
                apiJSON<VPNStatus>('/api/v1/vpn/status'),
                readPeers(),
                apiJSON<{ subscriptions?: Array<{ id?: number; name?: string; owner?: string }> }>(
                    '/api/v1/subscriptions',
                ),
            ]);
            // The person's own come first; the rest keep the server's order.
            const accessible = (subscriptionPayload.subscriptions ?? [])
                .filter((item): item is Subscription => (
                    Number.isInteger(item.id) && (item.id ?? 0) > 0 && !!item.name?.trim()
                ))
                .map((item) => ({ id: item.id, name: item.name.trim(), owner: item.owner }))
                .sort((a, b) => Number(b.owner === own) - Number(a.owner === own));
            const entitlementPayloads = await Promise.all(accessible.map(
                (subscription) => apiJSON<{ entitlements?: Entitlement[] }>(
                    `/api/v1/subscriptions/${subscription.id}/entitlements`,
                ),
            ));
            const now = Date.now();
            // Only an administrator can give the right, so only an
            // administrator is offered a subscription without it.
            // Hakkı yalnız yönetici verebilir; hakkı olmayan abonelik yalnız
            // ona sunulur.
            const next = accessible
                .map((subscription, index) => ({
                    ...subscription,
                    right: vpnRight(entitlementPayloads[index]?.entitlements ?? [], now),
                }))
                .filter((holder) => isAdmin || holder.right.state === 'active');
            setStatus(server);
            setPeers(listed);
            setSubscriptions(accessible);
            setHolders(next);
            setSelectedID((current) => (
                next.some((holder) => holder.id === current) ? current : next[0]?.id ?? null
            ));
            return listed;
        } catch (error) {
            setLoadError(asApiError(error));
            return null;
        } finally {
            setLoading(false);
        }
    }, [isAdmin, own]);

    // Adding a device carries an identity the server keeps (D-029): a lost
    // answer has been asked for once more before this page hears of it, and at
    // most one device was made. When there is still no result the devices are
    // read again, and nothing is added or removed until that read answers.
    // Cihaz ekleme, sunucunun sakladığı bir kimlik taşır (D-029). Sonuç yine
    // yoksa cihazlar yeniden okunur; o okuma yanıtlanana dek hiçbir şey
    // eklenmez ya da kaldırılmaz.
    const answer = useLostAnswer(async () => {
        const listed = await load();
        return listed
            ? { state: 'known', value: listed, observedAt: Date.now() }
            : { state: 'unknown', reason: { message: '' } };
    });
    // The device that was made while its settings, shown only once, did not
    // reach this page.
    // Yapılan, ama yalnızca bir kez gösterilen ayarları bu sayfaya ulaşmayan
    // cihaz.
    const [configNotShown, setConfigNotShown] = useState<string | null>(null);

    useEffect(() => {
        void load();
    }, [load]);

    // "Myself", or the account's name; its subscription too when the account
    // has more than one.
    const whoIs = useCallback((subscription: Subscription) => {
        const mine = subscription.owner === own;
        const person = mine ? t('vpn.myself') : subscription.owner || planText(subscription.name, t);
        const several = subscriptions.filter((item) => item.owner === subscription.owner).length > 1;
        return several ? `${person} · ${planText(subscription.name, t)}` : person;
    }, [own, subscriptions, t]);

    const holder = holders.find((item) => item.id === selectedID) ?? null;
    const wantedPort = status?.policy?.listen_port;
    const port = status?.port ?? wantedPort;
    const otherPort = !!status?.running && !!port && !!wantedPort && port !== wantedPort;
    const locked = busyAction !== null || answer.holding;
    // Said on top only when no device below says it already.
    const listNotApplied = isAdmin && !!status?.running && status.sync?.in_sync === false
        && peers.every((peer) => peer.sync_state === 'applied');

    const setup = async () => {
        setBusyAction('setup');
        serverRefusal.clear();
        try {
            await apiJSON('/api/v1/vpn/setup', { ...JSON_POST, body: '{}' });
            showToast('success', t('vpn.setupDone'));
            // The VPN service and its firewall rule changed what the component
            // records and the firewall page show.
            // VPN hizmeti ve güvenlik duvarı kuralı bileşen kayıtlarını değiştirdi.
            invalidate('components');
        } catch (error) {
            serverRefusal.refuse(asApiError(error), 'vpn.setupFailed');
        }
        await load();
        setBusyAction(null);
    };

    const resync = async (busy = 'sync') => {
        setBusyAction(busy);
        serverRefusal.clear();
        try {
            await apiJSON('/api/v1/vpn/sync', { ...JSON_POST, body: '{}' });
            showToast('success', t('vpn.resyncDone'));
        } catch (error) {
            serverRefusal.refuse(asApiError(error), 'vpn.resyncFailed');
        }
        await load();
        setBusyAction(null);
    };

    const acknowledgeDelivery = async (receipt: IssuedDevice) => {
        setBusyAction('ack');
        try {
            await apiJSON(`/api/v1/vpn/peers/${receipt.id}/ack`, {
                ...JSON_POST,
                body: JSON.stringify({ delivery_token: receipt.deliveryToken }),
            });
            setIssued((current) => current?.id === receipt.id
                ? { ...current, acknowledged: true, ackError: undefined }
                : current);
        } catch (error) {
            const ackError = asApiError(error);
            setIssued((current) => current?.id === receipt.id
                ? { ...current, acknowledged: false, ackError }
                : current);
        }
        await load();
        setBusyAction(null);
    };

    // The existing grant, as the Store sends it; the server's rules, its audit
    // record and its check of the VPN program stay its own. That check reads
    // the stored record of the server's programs, which may be old: then the
    // programs are looked at once and the same grant is sent once more.
    // Var olan hak verme. Sunucunun program kaydı eskiyse programlara bir kez
    // bakılır ve aynı istek bir kez daha gönderilir.
    const giveRight = async (id: number, say: (next: AddStep) => void): Promise<{ problem: ApiError; sentence: TranslationKey } | null> => {
        const refused = (problem: ApiError) => ({ problem, sentence: 'vpn.rightRefused' as const });
        const send = () => {
            say('right');
            return fetch(`/api/v1/subscriptions/${id}/entitlements`, { ...JSON_POST, body: JSON.stringify({ product_id: 'vpn' }) });
        };
        try {
            let res = await send();
            if (res.status === 409) {
                const problem = await readApiError(res);
                if (problem.code) return refused(problem);
                say('check');
                const checked = await fetch('/api/v1/managed-services/scan', { method: 'POST', cache: 'no-store' });
                if (!checked.ok) return refused(await readApiError(checked));
                invalidate('components');
                res = await send();
            }
            return res.ok ? null : refused(await readApiError(res));
        } catch {
            return { problem: { message: '' }, sentence: 'vpn.rightNoAnswer' };
        }
    };

    // The right, when it is missing, and then the device. The answer is the
    // device with its settings; without one the page already says what happened.
    // Eksikse hak, sonra cihaz. Yanıt, ayarlarıyla birlikte cihazdır; yanıt
    // yoksa ne olduğu sayfada söylenmiştir.
    const addTo = async (name: string, target: Holder, report?: OperationReport): Promise<IssuedDevice | null> => {
        const { right } = target;
        const say = (next: AddStep) => {
            setStep(next);
            const first = next !== 'device';
            const row = (id: AddStep, state: OperationStep['state']): OperationStep => ({
                id, state, label: t(ADD_STEPS[id]), since: state === 'running' ? Date.now() : undefined,
            });
            report?.steps([row(first ? next : 'right', first ? 'running' : 'done'), row('device', first ? 'pending' : 'running')]);
        };
        setBusyAction('create');
        setConfigNotShown(null);
        setRightGiven(false);
        addRefusal.clear();
        if (right.state !== 'active') {
            const failed = await giveRight(target.id, say);
            if (failed) {
                addRefusal.refuse(failed.problem, failed.sentence);
                await load();
                return null;
            }
            // Said if the device then fails, and the next press only adds it.
            setRightGiven(true);
            setHolders((list) => list.map((item) => (item.id === target.id ? { ...item, right: { state: 'active' } } : item)));
            invalidate('plans');
        }
        say('device');
        // Asked of the devices that are read again when there is no
        // result: do they name this device? Only where no device had that
        // name before, so that one of the same name is not taken for it.
        // When they do, the device was made and its settings never arrived:
        // the page says what to do about that.
        // Sonuç yokken yeniden okunan cihazlara sorulur: bu cihazı
        // adlandırıyorlar mı? Yalnız o adda bir cihaz önceden yoksa.
        const named = (list: unknown) => Array.isArray(list) && list.some((peer) => (peer as VPNPeer).name === name);
        const settingsLost = () => {
            setConfigNotShown(name);
            setNewName('');
            setRightGiven(false);
        };
        const res = await answer.send('/api/v1/vpn/peers', {
            ...JSON_POST,
            body: JSON.stringify({ name, subscription_id: target.id }),
        }, named(peers) ? undefined : {
            shows: ([read]) => named(read?.value),
            made: () => {
                answer.dismiss();
                settingsLost();
            },
        });
        // No result of its own: the notice is up and the devices are being
        // read again.
        // Kendi sonucu yok: bildirim açıldı, cihazlar yeniden okunuyor.
        if (!res) return null;
        answer.settle();
        if (!res.ok) {
            const problem = await readApiError(res);
            // The answer was lost and asked for again: the device was made,
            // and its settings cannot be shown a second time. That is said in
            // place, with what to do, and the list is read so the device is
            // there to remove.
            // Yanıt kayboldu ve yeniden soruldu: cihaz yapıldı ve ayarları
            // ikinci kez gösterilemez. Bu, ne yapılacağıyla birlikte yerinde
            // söylenir; cihaz kaldırılabilsin diye liste okunur.
            if (resultNotKept(problem)) settingsLost();
            else addRefusal.refuse(problem, 'vpn.addFailed');
            await load();
            return null;
        }
        let created: { id?: number; client_config?: string; delivery_token?: string } | null;
        try {
            created = await res.json();
        } catch {
            created = null;
        }
        // Made, but the answer that carried its settings came broken.
        if (!created?.id || !created.client_config || !created.delivery_token) {
            settingsLost();
            await load();
            return null;
        }
        return {
            id: created.id,
            name,
            config: created.client_config,
            deliveryToken: created.delivery_token,
            acknowledged: false,
        };
    };

    // A right that was stopped or ran out is given again only after the
    // panel's own question, and the work then runs in its progress window.
    // Durdurulmuş ya da süresi bitmiş hak, yalnız panelin kendi sorusundan
    // sonra yeniden verilir.
    const askAndAdd = async (name: string, target: Holder, right: Extract<VPNRight, { state: 'ended' }>) => {
        const who = target.owner ? `${planText(target.name, t)} (${target.owner})` : planText(target.name, t);
        const date = right.until ? formatDate(right.until, locale) : '';
        const said = !date ? 'vpn.again.stopped' : right.ranOut ? 'vpn.again.ranOut' : 'vpn.again.stoppedUntil';
        let made: IssuedDevice | null = null;
        await confirmAction({
            title: t('vpn.again.title'),
            message: t(said, { name: who, date }),
            confirmLabel: t('vpn.again.confirm'),
            progressTitle: t('vpn.adding', { name }),
            action: async (report) => {
                made = await addTo(name, target, report);
            },
        });
        return made as IssuedDevice | null;
    };

    const addDevice = async (event: FormEvent) => {
        event.preventDefault();
        // Enter in the name field reaches here while the button is off.
        // Ad alanındaki Enter, düğme kapalıyken de buraya ulaşır.
        if (adding.current || locked || otherPort || !holder) return;
        const name = newName.trim();
        if (!name) {
            setNameMissing(true);
            nameField.current?.focus();
            return;
        }
        adding.current = true;
        try {
            const receipt = holder.right.state === 'ended'
                ? await askAndAdd(name, holder, holder.right)
                : await addTo(name, holder);
            if (!receipt) return;
            setIssued(receipt);
            setNewName('');
            setRightGiven(false);
            setStep(null);
            await acknowledgeDelivery(receipt);
        } finally {
            adding.current = false;
            setStep(null);
            setBusyAction(null);
        }
    };

    // The same request removes a device and, when the first try did not get
    // through to the VPN, tries again.
    const revoke = (peer: VPNPeer) => apiJSON(`/api/v1/vpn/peers/${peer.id}`, { method: 'DELETE' });
    const removePeer = (peer: VPNPeer) => confirmAction({
        title: t('vpn.deleteTitle', { name: peer.name }),
        message: t('vpn.deleteConfirm'),
        confirmLabel: t('common.remove'),
        tone: 'danger',
        progressTitle: t('vpn.removing', { name: peer.name }),
        action: async () => {
            setBusyAction(`peer-${peer.id}`);
            serverRefusal.clear();
            let failed: ApiError | null = null;
            try {
                await revoke(peer);
            } catch (error) {
                failed = asApiError(error);
            }
            await load();
            setBusyAction(null);
            return failed
                ? { state: 'failed', reason: refusalText(failed, t, 'vpn.removeFailed') }
                : { state: 'done', message: t('vpn.peerRemoved') };
        },
    });
    const removeAgain = async (peer: VPNPeer) => {
        setBusyAction(`peer-${peer.id}`);
        serverRefusal.clear();
        try {
            await revoke(peer);
            showToast('success', t('vpn.peerRemoved'));
        } catch (error) {
            serverRefusal.refuse(asApiError(error), 'vpn.removeFailed');
        }
        await load();
        setBusyAction(null);
    };

    const wasSeen = useCallback(async (id: number) => (
        (await readPeers()).some((peer) => peer.id === id && peer.last_handshake > 0)
    ), []);
    const closeWindow = () => {
        setIssued(null);
        void load();
    };

    if (loading) {
        return (
            <div className="flex items-center justify-center p-4 py-20 sm:p-6 md:p-8">
                <Spinner />
            </div>
        );
    }

    // The server stopped offering VPN since the page was opened.
    // Sayfa açıldıktan sonra sunucu VPN sunmayı bıraktı.
    if (status && !status.installed && !isAdmin) {
        return <VPNNotOffered />;
    }

    const reload = async () => {
        setBusyAction('load');
        await load();
        setBusyAction(null);
    };
    const notRead = loadError && (
        <div className="space-y-3">
            <ErrorBanner error={loadError} sentence="vpn.loadFailed" />
            <Button icon={RefreshCw} loading={busyAction === 'load'} disabled={busyAction !== null} onClick={() => void reload()}>{t('common.retry')}</Button>
        </div>
    );

    if (!status) {
        return (
            <div className="p-4 sm:p-6 md:p-8">
                <PageHeader title={t('vpn.title')} actions={<HelpButton serviceId="wireguard" name="WireGuard VPN" />} />
                {notRead}
            </div>
        );
    }

    const addForm = holder && (
        <form onSubmit={(event) => void addDevice(event)} noValidate>
            <div className="flex flex-wrap items-end gap-3">
                <label className="block min-w-0">
                    <span className="mb-1 block text-sm font-medium text-fg-muted">{t('vpn.deviceName')}</span>
                    <input
                        ref={nameField}
                        value={newName}
                        onChange={(event) => {
                            setNewName(event.target.value);
                            setNameMissing(false);
                        }}
                        disabled={busyAction === 'create'}
                        placeholder={t('vpn.peerNamePlaceholder')}
                        maxLength={60}
                        aria-invalid={nameMissing || undefined}
                        aria-describedby={nameMissing ? 'vpn-name-missing' : undefined}
                        className={`${inputClass} field-md max-sm:min-h-11`}
                    />
                </label>
                {holders.length > 1 && (
                    <label className="block min-w-0">
                        <span className="mb-1 block text-sm font-medium text-fg-muted">{t('vpn.who')}</span>
                        <select
                            value={holder.id}
                            onChange={(event) => setSelectedID(Number(event.target.value))}
                            disabled={busyAction === 'create'}
                            className={`${inputClass} field-md max-sm:min-h-11`}
                        >
                            {holders.map((item) => <option key={item.id} value={item.id}>{whoIs(item)}</option>)}
                        </select>
                    </label>
                )}
                <Button type="submit" variant="primary" icon={Plus} loading={busyAction === 'create'} disabled={locked || otherPort} className="min-h-[2.375rem] max-sm:min-h-11">
                    {t('vpn.addDevice')}
                </Button>
            </div>
            {nameMissing && <p id="vpn-name-missing" role="alert" className="mt-2 text-sm text-danger">{t('vpn.nameMissing')}</p>}
            {/* One subscription and it is somebody else's: no choice, but said. */}
            {holders.length === 1 && holder.owner && holder.owner !== own && (
                <p className="mt-3 text-sm text-fg-muted">{t('vpn.whoOnly', { who: whoIs(holder) })}</p>
            )}
            {step
                ? <Checking className="mt-3" label={t(ADD_STEPS[step])} />
                : holder.right.state !== 'active' && (
                    <p className="mt-3 text-sm text-fg-muted" data-vpn-right={holder.right.state}>
                        {t(holder.right.state === 'none' ? 'vpn.rightComesAlong' : 'vpn.rightEnded')}
                    </p>
                )}
        </form>
    );

    return (
        <div className="p-4 sm:p-6 md:p-8">
            <PageHeader
                title={t('vpn.title')}
                badge={(
                    <Tag tone={status.running ? 'success' : status.installed ? 'warning' : 'neutral'}>
                        {t(status.running ? 'vpn.running' : status.installed ? 'vpn.notRunning' : 'vpn.stateNotInstalled')}
                    </Tag>
                )}
                actions={(
                    <>
                        <HelpButton serviceId="wireguard" name="WireGuard VPN" />
                        <Button icon={RefreshCw} loading={busyAction === 'load'} disabled={busyAction !== null} onClick={() => void reload()}>
                            {t('files.refresh')}
                        </Button>
                    </>
                )}
            />

            <div className="max-w-4xl space-y-5">
                {notRead}
                <ErrorBanner error={serverRefusal.refusal?.problem ?? null} sentence={serverRefusal.refusal?.sentence} />
                {!status.installed && (
                    <Blocked
                        text={t('vpn.notInstalled')}
                        action={(
                            <Button
                                variant="primary"
                                icon={Server}
                                disabled={busyAction !== null}
                                onClick={() => navigate('/components?component=wireguard&install=')}
                            >
                                {t('vpn.installWireGuard')}
                            </Button>
                        )}
                    />
                )}
                {status.installed && !status.running && (
                    <Blocked
                        text={t(isAdmin ? 'vpn.serverStopped' : 'vpn.serverStoppedOthers')}
                        action={isAdmin && (
                            <Button variant="primary" icon={Power} loading={busyAction === 'setup'} disabled={busyAction !== null} onClick={() => void setup()}>
                                {t('vpn.setup')}
                            </Button>
                        )}
                    />
                )}
                {otherPort && <Blocked text={t(isAdmin ? 'vpn.otherPort' : 'vpn.otherPortOthers', { port: String(port), wanted: String(wantedPort) })} />}
                {listNotApplied && (
                    <Blocked
                        text={t('vpn.listNotApplied')}
                        action={(
                            <Button variant="primary" icon={RefreshCw} loading={busyAction === 'sync'} disabled={busyAction !== null} onClick={() => void resync()}>
                                {t('vpn.resync')}
                            </Button>
                        )}
                    />
                )}

                {status.running && (
                    <section className="rounded-xl border border-border-strong bg-surface p-5" data-vpn-add="">
                        <h2 className="font-semibold text-fg">{t('vpn.addPeer')}</h2>
                        <p className="mb-4 mt-1 text-sm text-fg-muted">{t('vpn.addHint')}</p>
                        <ResultUnknown answer={answer} className="mb-4" />
                        <OnceOnlyNotice
                            text={configNotShown === null ? null : t('vpn.configNotShown', { name: configNotShown })}
                            onClose={() => setConfigNotShown(null)}
                            className="mb-4"
                        />
                        <ErrorBanner error={addRefusal.refusal?.problem ?? null} sentence={addRefusal.refusal?.sentence} className="mb-4" />
                        {rightGiven && busyAction !== 'create' && <p role="status" className="mb-4 text-sm text-fg">{t('vpn.rightGiven')}</p>}
                        {addForm || (isAdmin ? (
                            <div className="flex flex-wrap items-center gap-3">
                                <p className="min-w-0 flex-1 basis-56 text-sm text-fg">{t('vpn.noSubscription')}</p>
                                <Button onClick={() => navigate('/domains')}>{t('nav.domains')}</Button>
                            </div>
                        ) : <p className="text-sm text-fg-muted">{t('vpn.notOffered')}</p>)}
                    </section>
                )}

                {(status.running || peers.length > 0) && (
                    <section className="rounded-xl border border-border-strong bg-surface p-5">
                        <h2 className="font-semibold text-fg">{t('vpn.peers')}</h2>
                        {peers.length === 0
                            ? <p className="mt-2 text-sm text-fg-muted">{t('vpn.noPeers')}</p>
                            : (
                                <ul className="mt-2 divide-y divide-border">
                                    {peers.map((peer) => {
                                        const owner = subscriptions.find((item) => item.id === peer.subscription_id);
                                        return (
                                            <DeviceRow
                                                key={peer.id}
                                                peer={peer}
                                                who={subscriptions.length > 1 ? (owner ? whoIs(owner) : planText(peer.subscription, t) || '') : ''}
                                                running={status.running}
                                                isAdmin={isAdmin}
                                                locked={locked}
                                                busy={busyAction === `peer-${peer.id}`}
                                                onRemove={() => void removePeer(peer)}
                                                onAgain={() => void (peer.desired_state === 'revoked' ? removeAgain(peer) : resync(`peer-${peer.id}`))}
                                            />
                                        );
                                    })}
                                </ul>
                            )}
                        {/* 8 Dec 2026: what a device reaches through the VPN, said only while the filter is in place now. */}
                        {vpnReachShown(status) && <p className="mt-4 border-t border-border pt-3 text-xs leading-relaxed text-fg-muted">{t('vpn.reach')}</p>}
                    </section>
                )}

                {isAdmin && status.installed && (
                    <section className="rounded-xl border border-border-strong bg-surface p-5">
                        <details data-vpn-details="">
                            <summary className="cursor-pointer font-semibold text-fg">{t('vpn.details')}</summary>
                            <dl className="mt-4 grid gap-x-6 gap-y-1 text-sm sm:grid-cols-[auto_1fr] sm:gap-y-3">
                                <Detail label={t('vpn.address')}>
                                    {status.endpoint ? `${status.endpoint}, ${(status.policy?.listen_protocol ?? 'udp').toUpperCase()} ${port ?? ''}` : t('vpn.valueUnavailable')}
                                </Detail>
                                <Detail label={t('vpn.network')}>{status.policy?.network ?? t('vpn.valueUnavailable')}</Detail>
                                <Detail label={t('vpn.publicKey')} copy={status.server_public_key}>
                                    {status.server_public_key || t('vpn.valueUnavailable')}
                                </Detail>
                            </dl>
                            <div className="mt-5 flex flex-wrap items-center gap-3">
                                <Button icon={RefreshCw} loading={busyAction === 'sync'} disabled={busyAction !== null || !status.running} onClick={() => void resync()} className="max-sm:min-h-11">
                                    {t('vpn.resync')}
                                </Button>
                                <p className="min-w-0 flex-1 basis-56 text-xs text-fg-muted">{t('vpn.resyncHint')}</p>
                            </div>
                        </details>
                    </section>
                )}
            </div>

            {issued && (
                <VPNDeviceWindow
                    device={issued}
                    port={port ?? 0}
                    isAdmin={isAdmin}
                    busy={busyAction === 'ack'}
                    wasSeen={wasSeen}
                    onConfirmAgain={() => void acknowledgeDelivery(issued)}
                    onClose={closeWindow}
                />
            )}
        </div>
    );
}

function Detail({ label, copy, children }: { label: string; copy?: string; children: ReactNode }) {
    const { t } = useI18n();
    return (
        <>
            <dt className="text-fg-muted">{label}</dt>
            <dd className="mb-2 flex min-w-0 flex-wrap items-center gap-2 text-fg sm:mb-0">
                <span className="min-w-0 break-all">{children}</span>
                {copy && (
                    <Button icon={Copy} aria-label={`${t('vpn.copy')}: ${label}`} onClick={() => void navigator.clipboard.writeText(copy).then(
                        () => showToast('success', t('vpn.copied')),
                        () => showToast('error', t('vpn.copyFailed')),
                    )}>{t('vpn.copy')}</Button>
                )}
            </dd>
        </>
    );
}

// One device: its name, whose it is, and one plain state. A change the server
// has not carried out is the state, with the button that tries again.
function DeviceRow({ peer, who, running, isAdmin, locked, busy, onRemove, onAgain }: {
    peer: VPNPeer;
    who: string;
    /** The VPN itself runs; while it is stopped nothing is connected. */
    running: boolean;
    isAdmin: boolean;
    locked: boolean;
    busy: boolean;
    onRemove: () => void;
    onAgain: () => void;
}) {
    const { t, locale } = useI18n();
    const removing = peer.desired_state === 'revoked';
    const settled = !removing && peer.sync_state === 'applied';
    const failed = peer.sync_state === 'error';
    const online = running && settled && peer.last_handshake > 0 && Date.now() / 1000 - peer.last_handshake < 180;
    const used = peer.rx_bytes + peer.tx_bytes;
    const reason = failed && peer.sync_error ? SYNC_REASONS[peer.sync_error] : undefined;

    const line = settled
        ? [
            online
                ? t('vpn.onlineNow')
                : peer.last_handshake > 0
                    ? t('vpn.lastSeen', { time: formatDateTime(new Date(peer.last_handshake * 1000), locale) })
                    : t('vpn.neverConnected'),
            used > 0 ? t('vpn.used', { amount: fmtBytes(used) }) : '',
        ].filter(Boolean).join(' · ')
        : [
            t(removing ? (failed ? 'vpn.removeStuck' : 'vpn.removeWaits') : failed ? 'vpn.addStuck' : 'vpn.addWaits'),
            reason ? t(reason) : '',
            // The server repeats a removal by itself every minute; a device it
            // could not add waits for the administrator.
            removing ? t('vpn.triesItself') : isAdmin ? '' : t('vpn.askProvider'),
        ].filter(Boolean).join(' ');
    const tag = settled
        ? <Tag tone={online ? 'success' : 'neutral'}>{t(online ? 'vpn.online' : 'vpn.offline')}</Tag>
        : (
            <Tag tone={failed ? 'danger' : 'warning'}>
                {t(removing ? (failed ? 'vpn.tag.notRemoved' : 'vpn.tag.removing') : failed ? 'vpn.tag.notAdded' : 'vpn.tag.adding')}
            </Tag>
        );

    return (
        <li className="flex flex-wrap items-center gap-x-4 gap-y-3 py-3 last:pb-0" data-vpn-device={peer.id}>
            <div className="min-w-0 flex-1 basis-60">
                <p className="break-words font-semibold text-fg">{peer.name}</p>
                {who && <p className="break-words text-sm text-fg-muted">{t('vpn.whoOnly', { who })}</p>}
                <p className={`break-words text-sm ${settled ? 'text-fg-muted' : 'text-fg'}`}>{line}</p>
            </div>
            <div className="flex flex-wrap items-center gap-3 max-sm:w-full">
                {tag}
                {(removing || (!settled && isAdmin)) && (
                    <Button icon={RefreshCw} loading={busy} disabled={locked} onClick={onAgain} aria-label={t('vpn.tryAgainFor', { name: peer.name })} className="max-sm:min-h-11">
                        {t('common.retry')}
                    </Button>
                )}
                {!removing && (
                    <Button icon={Trash2} disabled={locked} onClick={onRemove} aria-label={t('vpn.removeDevice', { name: peer.name })} className="max-sm:min-h-11">
                        {t('common.remove')}
                    </Button>
                )}
            </div>
        </li>
    );
}
