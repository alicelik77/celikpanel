import { Suspense, lazy, useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { ArrowUpCircle, Bot, ExternalLink, KeyRound, Loader2, Play, RotateCw, ScrollText, Square, Trash2 } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { Button, Dialog, ErrorBanner, Field, RemoteGate, inputClass } from './ui';
import { readApiError, type ApiError } from '../lib/apiError';
import { invalidate, readRemote, useRefreshEvery, useRemote } from '../lib/remote';
import {
    decodeDomainServiceApps,
    newOperationID,
    type DomainServiceAppEntry,
    type DomainServiceAppsView,
    type ServiceAppInstall,
    type ServiceAppOperation,
} from '../lib/serviceApps';
import { AdminInstallLink } from './AdminInstallLink';
import { ServiceAppRisk } from './ServiceAppRisk';
import { hasRuntimeLine, runtimeLine } from '../lib/serviceAppRuntime';
import { PasswordInput } from './PasswordInput';
import { passwordAcceptable } from '../lib/passwordPolicy';
import { confirmAction } from '../lib/confirmAction';
import { useAuth } from '../auth/AuthContext';

const ProgramVirusScan = lazy(() => import('./ProgramVirusScan').then((module) => ({ default: module.ProgramVirusScan })));

// The domain's "AI & automation" tab (alpha.118, docs/AI-APPS.md): the apps
// the administrator offers, each with its risk summary; the installed app with
// its state, start/stop, log, keys, update and removal; and the running or
// last operation, with who acts and what comes next. The operation runs on
// the server: this page only reads it (every few seconds while it runs) and
// never starts anything by reading. A request whose answer was lost is sent
// again with the same operation identity, so the server answers the same
// operation instead of starting a second one.
//
// Alan adının "Yapay zekâ ve otomasyon" sekmesi. İşlem sunucuda sürer; bu sayfa
// yalnız okur. Yanıtı yiten istek aynı işlem kimliğiyle yeniden gönderilir.

async function sendJSON(url: string, method: string, body: unknown): Promise<{ res: Response | null }> {
    try {
        const res = await fetch(url, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
        return { res };
    } catch {
        return { res: null };
    }
}

function Notice({ tone = 'warning', children }: { tone?: 'warning' | 'danger' | 'info'; children: ReactNode }) {
    const palette = tone === 'danger' ? 'border-danger/30 bg-danger/10 text-danger' : tone === 'info' ? 'border-border bg-surface-2 text-fg-muted' : 'border-warning/30 bg-warning/10 text-warning';
    return <div className={`rounded-lg border px-3 py-2.5 text-sm ${palette}`}>{children}</div>;
}

// offerNew (alpha.138): false where the site's type refuses a new app
// (sections.ts NEW_REFUSED_ON); the card then shows only the app the domain
// already holds, so it can be managed and removed, and no catalogue.
// republishRefused: a program record is on the domain (or the domain is a
// program's), so the server refuses installing again and updating (either
// would take the domain from the program): neither is offered.
// notServing: the domain does not serve this app (its type is another kind),
// so the app is not opened at the domain's address.
// Each comes from the domain's type and records (ProgramsSection.tsx).
export function DomainServiceApps({ domainId, offerNew = true, republishRefused = false, notServing = false }: {
    domainId: number; domainName: string; offerNew?: boolean; republishRefused?: boolean; notServing?: boolean;
}) {
    const { t } = useI18n();
    const url = `/api/v1/domains/${domainId}/service-apps`;
    const view = useRemote(url, decodeDomainServiceApps);
    const running = view.remote.state === 'known' && view.remote.value.operation?.state === 'running';
    useRefreshEvery(view, 4000, running);
    // An install or a removal that finished changed the site's type, which
    // decides the domain page's cards: the domain list reads again (as the
    // programs card does).
    // Biten kurulum ya da kaldırma sitenin türünü değiştirdi; liste yeniden okunur.
    const operation = view.remote.state === 'known' && view.remote.value.operation
        ? `${view.remote.value.operation.id}:${view.remote.value.operation.state}` : undefined;
    const lastOp = useRef<string | undefined>(undefined);
    useEffect(() => {
        if (lastOp.current && lastOp.current.endsWith(':running') && operation !== lastOp.current) invalidate('domains');
        lastOp.current = operation;
    }, [operation]);
    const [failure, setFailure] = useState<ApiError | null>(null);
    const [lost, setLost] = useState(false);
    const [installing, setInstalling] = useState<DomainServiceAppEntry | null>(null);

    const after = async (res: Response | null, done?: () => void) => {
        if (!res) {
            setLost(true);
            await view.retry();
            return false;
        }
        setLost(false);
        if (!res.ok) {
            setFailure(await readApiError(res));
            await view.retry();
            return false;
        }
        setFailure(null);
        done?.();
        await view.retry();
        return true;
    };

    return (
        <RemoteGate remote={view.remote} checking={t('svcapps.checking')} failed={t('svcapps.unknown')} onRetry={() => void view.retry()} busy={view.reading}>
            {(shown) => {
                const v = shown.value;
                return (
                    <div className="space-y-4">
                        <div>
                            <h3 className="flex items-center gap-2 text-base font-semibold text-fg"><Bot className="h-5 w-5 text-primary" />{t('svcapps.title')}</h3>
                            <p className="mt-1 text-sm text-fg-muted">{t('svcapps.desc')}</p>
                        </div>
                        {lost && <Notice tone="info">{t('svcapps.reason.agent_unreachable')}</Notice>}
                        <ErrorBanner error={failure} />
                        {/* alpha.127: a refusal for a hold sends the administrator to where it is lifted. */}
                        {failure?.code === 'SERVICE_APP' && failure.reason === 'held' && <AdminInstallLink to="/addons?view=catalog" label={t('adminNext.openCatalog')} />}
                        {(v.install || offerNew) && <Blockers view={v} />}
                        {v.operation && <OperationLine op={v.operation} />}
                        {v.install ? (
                            <>
                                <InstalledApp view={v} install={v.install} base={url} after={after} onReinstall={setInstalling} republishRefused={republishRefused} notServing={notServing} />
                                <Suspense fallback={null}><ProgramVirusScan domainId={domainId} domainName={v.domain} /></Suspense>
                            </>
                        ) : offerNew ? (
                            <Catalog view={v} onInstall={setInstalling} />
                        ) : null}
                        {installing && (
                            <InstallDialog
                                app={installing}
                                domain={v.domain}
                                url={url}
                                onClose={() => setInstalling(null)}
                                after={after}
                            />
                        )}
                    </div>
                );
            }}
        </RemoteGate>
    );
}

function Blockers({ view }: { view: DomainServiceAppsView }) {
    const { t } = useI18n();
    if (!view.permission_granted) return <Notice>{t('svcapps.notGranted', { grantor: view.permission_grantor ?? '' })}</Notice>;
    if (view.suspended) return <Notice>{t('svcapps.suspended')}</Notice>;
    if (!view.has_site) return <Notice>{t('svcapps.noSite')}</Notice>;
    if (!view.install && !view.certificate) return <Notice>{t('svcapps.noCertificate')}</Notice>;
    if (!view.availability_known) return <Notice tone="info">{t('svcapps.availabilityUnknown')}</Notice>;
    return null;
}

// A failed operation whose reason has its own sentence is said in the
// reader's language; the server's message beside it (the Agent's English,
// a system's error text) is the administrator's only, marked as the
// server's answer (R4a, 9 Dec 2026, as the Programs tab since alpha.161).
// R4a fix round 9 (the lab's H1, the sweep): a reason without a sentence no
// longer shows the message to everyone; a person who is not the
// administrator reads that the administrator sees why (svcapps.op.askAdmin).
// Başarısız işlemde sunucunun iletisini yalnız yönetici görür.
function OperationLine({ op }: { op: ServiceAppOperation }) {
    const { t } = useI18n();
    const { role } = useAuth();
    if (op.state === 'running') {
        return (
            <Notice tone="info">
                <span className="flex items-start gap-2">
                    <Loader2 className="mt-0.5 h-4 w-4 shrink-0 animate-spin" />
                    {t('svcapps.op.running', { step: t(('svcapps.op.step.' + op.step) as TranslationKey) })}
                </span>
            </Notice>
        );
    }
    if (op.state === 'failed') {
        const kind = t(('svcapps.op.kind.' + op.kind) as TranslationKey);
        const guidanceKey = ('svcapps.reason.' + (op.reason ?? '')) as TranslationKey;
        const guidance = t(guidanceKey);
        const worded = guidance !== guidanceKey;
        return (
            <Notice tone={op.class === 'verified_failure' ? 'danger' : 'warning'}>
                <p className="font-medium">{t(('svcapps.op.failed.' + (op.class || 'unknown')) as TranslationKey, { kind })}</p>
                {worded && <p className="mt-1">{guidance}</p>}
                {!worded && role !== 'admin' && <p className="mt-1">{t('svcapps.op.askAdmin')}</p>}
                {op.message && role === 'admin' && <p className="mt-1 text-xs opacity-80" data-svcapps-server-said="">{t('svcapps.op.serverSaid', { message: op.message })}</p>}
            </Notice>
        );
    }
    if (op.message) return <Notice tone="info">{t('svcapps.op.done.note', { message: op.message })}</Notice>;
    return null;
}

// alpha.140: an offered app whose runtime is missing here gets the line built
// from the server's facts (lib/serviceAppRuntime.ts): what it needs, what this
// server has, and the next step: the administrator gets the action on
// Components (the Node.js version list, or Python's missing module), anyone
// else who acts. None when the app is closed for another reason.
// Çalışma ortamı eksik uygulamanın satırı sunucunun olgularından kurulur.
function RuntimeLineNote({ app }: { app: DomainServiceAppEntry }) {
    const { t } = useI18n();
    if (app.deferred || app.held || !app.offered) return null;
    const say = t as unknown as (key: string, vars?: Record<string, string | number>) => string;
    const admin = runtimeLine(app, 'admin', say);
    const account = runtimeLine(app, 'account', say);
    if (!admin || !account) return null;
    return <AdminInstallLink to={admin.action?.to} label={admin.action?.label} admin={admin.text} fallback={account.text} />;
}

// alpha.127: the administrator's own sentence for an app they hold or do not
// offer, with Catalog management where they decide; null otherwise.
// Yöneticinin beklettiği ya da sunmadığı uygulama için kendi cümlesi.
function adminClosed(app: DomainServiceAppEntry): TranslationKey | null {
    if (app.deferred) return null;
    if (app.held) return 'adminNext.svcapps.held';
    if (!app.offered && (app.refused_by ?? 'administrator') === 'administrator') return 'adminNext.svcapps.notOffered';
    return null;
}

function closedReason(app: DomainServiceAppEntry, t: (key: TranslationKey, vars?: Record<string, string | number>) => string): string {
    if (app.deferred) return t(('svcapps.deferred.' + app.deferred) as TranslationKey);
    if (app.held) return t('svcapps.heldNote');
    if (!app.offered) return t(('svcapps.closed.' + (app.refused_by ?? 'administrator')) as TranslationKey, { grantor: app.grantor ?? '' });
    if (!app.available) return hasRuntimeLine(app) ? 'runtime' : t(('svcapps.unavailable.' + (app.reason ?? 'probe_failed')) as TranslationKey);
    return '';
}

function Catalog({ view, onInstall }: { view: DomainServiceAppsView; onInstall: (app: DomainServiceAppEntry) => void }) {
    const { t } = useI18n();
    const blocked = !view.permission_granted || view.suspended || !view.has_site || !view.certificate || view.operation?.state === 'running';
    const offerable = view.apps.filter((app) => !app.deferred);
    const deferred = view.apps.filter((app) => app.deferred);
    return (
        <div className="space-y-3">
            <p className="text-xs text-fg-subtle">{t('svcapps.useSubdomain', { domain: view.domain })}</p>
            {offerable.map((app) => {
                const why = closedReason(app, t);
                return (
                    <div key={app.id} className="rounded-xl border border-border bg-surface p-4">
                        <div className="flex flex-wrap items-start justify-between gap-3">
                            <div className="min-w-0">
                                <div className="font-semibold text-fg">{app.name}</div>
                                <div className="text-xs text-fg-subtle">{app.vendor}</div>
                            </div>
                            <Button variant="primary" disabled={blocked || why !== ''} onClick={() => onInstall(app)}>{t('svcapps.install')}</Button>
                        </div>
                        {why && <p className="mt-2 text-sm text-warning">{adminClosed(app)
                            ? <AdminInstallLink to="/addons?view=catalog" label={t('adminNext.openCatalog')} admin={t(adminClosed(app)!)} fallback={why} />
                            : why === 'runtime' ? <RuntimeLineNote app={app} /> : why}</p>}
                        <details className="mt-3">
                            <summary className="cursor-pointer text-sm text-primary">{t('svcapps.risk.canDo')} · {t('svcapps.risk.remains')}</summary>
                            <div className="mt-3"><ServiceAppRisk app={app} /></div>
                        </details>
                    </div>
                );
            })}
            {deferred.length > 0 && (
                <details className="rounded-xl border border-border bg-surface-2 p-4">
                    <summary className="cursor-pointer text-sm font-medium text-fg-muted">{t('svcapps.admin.deferredTitle')}</summary>
                    <ul className="mt-2 space-y-2 text-sm text-fg-muted">
                        {deferred.map((app) => (
                            <li key={app.id}><span className="font-medium text-fg">{app.name}</span> — {closedReason(app, t)}</li>
                        ))}
                    </ul>
                </details>
            )}
        </div>
    );
}

type After = (res: Response | null, done?: () => void) => Promise<boolean>;

const decodeLogLines = (raw: unknown): string[] => {
    const lines = (raw as { lines?: unknown } | null)?.lines;
    if (!Array.isArray(lines)) throw new Error('shape');
    return lines.filter((l): l is string => typeof l === 'string');
};

function InstallDialog({ app, domain, url, onClose, after }: { app: DomainServiceAppEntry; domain: string; url: string; onClose: () => void; after: After }) {
    const { t } = useI18n();
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [secrets, setSecrets] = useState<Record<string, string>>({});
    const [confirmReplace, setConfirmReplace] = useState(false);
    const [readRisks, setReadRisks] = useState(false);
    const [busy, setBusy] = useState(false);
    // One identity for this install: a repeat after a lost answer is the same.
    const [operationID] = useState(newOperationID);
    const emailOK = /^\S+@\S+\.\S+$/.test(email);
    const ownerOK = !app.owner_login || (emailOK && passwordAcceptable(password, 'service_app_owner'));

    const submit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (!ownerOK || !confirmReplace || !readRisks) return;
        setBusy(true);
        const { res } = await sendJSON(url + '/install', 'POST', {
            app: app.id, operation_id: operationID, owner_email: email, owner_password: password, secrets, confirm_replace: true,
        });
        setBusy(false);
        if (await after(res)) {
            setPassword('');
            setSecrets({});
            onClose();
        }
    };

    return (
        <Dialog
            id="svcapps-install"
            title={t('svcapps.installTitle', { name: app.name, domain })}
            icon={Bot}
            width="lg"
            busy={busy}
            onDismiss={onClose}
            onSubmit={submit}
            noValidate
            footerLead={
                <label className="flex items-start gap-2 text-sm text-fg">
                    <input type="checkbox" className="mt-0.5 h-4 w-4 accent-primary" checked={readRisks} onChange={(e) => setReadRisks(e.target.checked)} />
                    {t('svcapps.readRisks', { name: app.name })}
                </label>
            }
            actions={
                <>
                    <Button type="button" onClick={onClose} disabled={busy}>{t('common.cancel')}</Button>
                    <Button type="submit" variant="primary" loading={busy} disabled={!ownerOK || !confirmReplace || !readRisks}>{t('svcapps.install')}</Button>
                </>
            }
        >
            <div className="space-y-4">
                <ServiceAppRisk app={app} />
                {app.owner_login && (
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Field label={t('svcapps.ownerEmail')} htmlFor="svcapps-owner-email">
                            <input id="svcapps-owner-email" type="email" autoComplete="off" className={`${inputClass} field-lg`} value={email} onChange={(e) => setEmail(e.target.value)} />
                        </Field>
                        <Field label={t('svcapps.ownerPassword')} htmlFor="svcapps-owner-password">
                            <PasswordInput id="svcapps-owner-password" field="service_app_owner" maxLength={128} value={password} onChange={setPassword} />
                        </Field>
                        <p className="text-xs text-fg-subtle sm:col-span-2">{t('svcapps.ownerHint')}</p>
                    </div>
                )}
                {(app.secrets ?? []).length > 0 && (
                    <div className="space-y-2">
                        <div className="text-sm font-medium text-fg">{t('svcapps.keysTitle')}</div>
                        {(app.secrets ?? []).map((secret) => (
                            <Field key={secret.key} label={secret.label} htmlFor={'svcapps-secret-' + secret.key}>
                                {secret.key.endsWith('_KEY') ? (
                                    <PasswordInput id={'svcapps-secret-' + secret.key}
                                        value={secrets[secret.key] ?? ''} onChange={(value) => setSecrets((s) => ({ ...s, [secret.key]: value }))} />
                                ) : (
                                    <input id={'svcapps-secret-' + secret.key} type="text" autoComplete="off" className={`${inputClass} field-lg`}
                                        value={secrets[secret.key] ?? ''} onChange={(e) => setSecrets((s) => ({ ...s, [secret.key]: e.target.value }))} />
                                )}
                            </Field>
                        ))}
                        <p className="text-xs text-fg-subtle">{t('svcapps.keyHint')}</p>
                    </div>
                )}
                {app.owner_login && email !== '' && !emailOK && <p className="text-xs text-warning">{t('svcapps.check.owner')}</p>}
                <label className="flex items-start gap-2 text-sm text-fg">
                    <input type="checkbox" className="mt-0.5 h-4 w-4 accent-primary" checked={confirmReplace} onChange={(e) => setConfirmReplace(e.target.checked)} />
                    {t('svcapps.confirmReplace', { domain, name: app.name })}
                </label>
            </div>
        </Dialog>
    );
}

function InstalledApp({ view, install, base, after, onReinstall, republishRefused, notServing }: {
    view: DomainServiceAppsView;
    install: ServiceAppInstall;
    base: string;
    after: After;
    onReinstall: (app: DomainServiceAppEntry) => void;
    republishRefused: boolean;
    notServing: boolean;
}) {
    const { t } = useI18n();
    const busy = view.operation?.state === 'running';
    const [acting, setActing] = useState('');
    const [logs, setLogs] = useState<{ install: boolean; lines: string[] } | null>(null);
    const [logsFailure, setLogsFailure] = useState<ApiError | null>(null);
    const [keysOpen, setKeysOpen] = useState(false);
    const [removeID, setRemoveID] = useState(newOperationID);
    const [opID, setOpID] = useState(newOperationID);
    const app = view.apps.find((a) => a.id === install.app_id);

    const act = async (path: string, body: unknown, label: string, done?: () => void) => {
        setActing(label);
        const { res } = await sendJSON(base + path, 'POST', body);
        setActing('');
        if (await after(res, done)) showToast('success', t('svcapps.actionDone'));
    };
    // Removing the app asks in the product's own confirmation (alpha.132; it
    // was a dialogue of its own): what stays, the heavier choice of deleting
    // the app's data too, and for that choice the domain typed out. A lost
    // answer keeps the identity, so asking again is the same removal.
    // Uygulamayı kaldırmak ürünün kendi onay penceresinde sorulur; verileri de
    // silmek için alan adı yazılır.
    const remove = () => void confirmAction({
        title: t('svcapps.uninstallTitle', { name: install.name, domain: view.domain }),
        message: t('svcapps.uninstallKeep'),
        tone: 'danger',
        confirmLabel: t('svcapps.uninstall'),
        option: {
            label: t('svcapps.removeData'),
            typedName: { value: view.domain, label: t('svcapps.confirmDomain', { domain: view.domain }), ignoreCase: true },
        },
        action: async (_report, answer) => {
            const { res } = await sendJSON(base + '/uninstall', 'POST', { operation_id: removeID, remove_data: answer.option, confirm_domain: answer.option ? answer.typed : '' });
            if (res) setRemoveID(newOperationID());
            await after(res);
        },
    });
    const readLogs = async (installLog: boolean) => {
        setActing(installLog ? 'installLog' : 'logs');
        setLogsFailure(null);
        const read = await readRemote(`${base}/logs?lines=200${installLog ? '&install=1' : ''}`, decodeLogLines);
        setActing('');
        if (read.state === 'known') setLogs({ install: installLog, lines: read.value });
        else setLogsFailure(read.reason);
    };

    const stateText = install.status_unknown ? t('svcapps.state.unknown')
        : install.active ? (install.serving ? t('svcapps.state.running') : t('svcapps.state.notServing'))
        : t('svcapps.state.stopped');
    const lastFailed = view.operation?.state === 'failed';
    const retryKind = lastFailed ? view.operation?.kind : undefined;
    return (
        <div className="space-y-3 rounded-xl border border-border bg-surface p-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <div className="font-semibold text-fg">{install.name} {install.version || install.target_version}</div>
                    <div className="text-sm text-fg-muted">
                        {stateText}{install.memory_mb ? ' · ' + t('svcapps.memory', { mb: install.memory_mb }) : ''}
                    </div>
                </div>
                {install.version && install.active && install.serving && !notServing && (
                    <a href={install.url} target="_blank" rel="noopener noreferrer"
                        className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface px-3 py-1.5 text-sm font-medium text-fg hover:bg-surface-2">
                        <ExternalLink className="h-4 w-4" />{t('svcapps.open')}
                    </a>
                )}
            </div>
            {install.held && <Notice><AdminInstallLink to="/addons?view=catalog" label={t('adminNext.openCatalog')} admin={t('adminNext.svcapps.held')} fallback={t('svcapps.heldNote')} /></Notice>}
            {/* alpha.141: an app withdrawn from the catalogue keeps running here and stays removable. / Katalogdan çıkarılan uygulama burada çalışır ve kaldırılabilir. */}
            {app?.withdrawn && <Notice tone="info">{t('svcapps.withdrawnInstalled', { name: install.name })}</Notice>}
            {install.needs_sandbox && <Notice tone="info">{t('svcapps.needsSandbox')}</Notice>}
            {install.update_available && !busy && !republishRefused && (
                <Notice tone="info">
                    <span className="flex flex-wrap items-center justify-between gap-2">
                        <span>{t('svcapps.updateNote')}</span>
                        <Button icon={ArrowUpCircle} loading={acting === 'update'} disabled={!!acting || install.held}
                            onClick={() => void act('/update', { operation_id: opID }, 'update', () => setOpID(newOperationID()))}>
                            {t('svcapps.update', { version: install.update_available })}
                        </Button>
                    </span>
                </Notice>
            )}
            <div className="flex flex-wrap gap-2">
                {install.version && !install.active && (
                    <Button icon={Play} loading={acting === 'start'} disabled={busy || !!acting || install.held || view.suspended} onClick={() => void act('/control', { action: 'start' }, 'start')}>{t('svcapps.start')}</Button>
                )}
                {install.version && install.active && (
                    <>
                        <Button icon={Square} loading={acting === 'stop'} disabled={busy || !!acting} onClick={() => void act('/control', { action: 'stop' }, 'stop')}>{t('svcapps.stop')}</Button>
                        <Button icon={RotateCw} loading={acting === 'restart'} disabled={busy || !!acting || install.held} onClick={() => void act('/control', { action: 'restart' }, 'restart')}>{t('svcapps.restart')}</Button>
                    </>
                )}
                <Button icon={ScrollText} loading={acting === 'logs'} disabled={!!acting} onClick={() => void readLogs(false)}>{t('svcapps.logs')}</Button>
                <Button icon={ScrollText} loading={acting === 'installLog'} disabled={!!acting} onClick={() => void readLogs(true)}>{t('svcapps.installLog')}</Button>
                {install.version && app && ((app.secrets ?? []).length > 0 || app.id === 'n8n') && (
                    <Button icon={KeyRound} disabled={busy || !!acting} onClick={() => setKeysOpen(true)}>{t('svcapps.keys')}</Button>
                )}
                {retryKind === 'install' && !install.version && app && !republishRefused && (
                    <Button icon={RotateCw} disabled={!!acting || closedReason(app, t) !== '' || !view.certificate} onClick={() => onReinstall(app)}>{t('svcapps.op.retry')}</Button>
                )}
                {retryKind === 'update' && !republishRefused && !app?.withdrawn && (
                    <Button icon={RotateCw} loading={acting === 'update'} disabled={!!acting} onClick={() => void act('/update', { operation_id: opID }, 'update', () => setOpID(newOperationID()))}>{t('svcapps.op.retry')}</Button>
                )}
                <Button variant="danger" icon={Trash2} disabled={busy || !!acting} onClick={remove}>{t('svcapps.uninstall')}</Button>
            </div>
            {/* The folder on the server is sent to the administrator only (D-053). */}
            <p className="text-xs text-fg-subtle" data-svcapps-independent="">{install.folder
                ? t('svcapps.independent', { unit: install.unit, folder: install.folder })
                : t('svcapps.independent.customer')}</p>
            <ErrorBanner error={logsFailure} />
            {logs && (
                <div>
                    <div className="mb-1 text-xs font-medium text-fg-muted">{t('svcapps.logsTitle')}</div>
                    <pre className="max-h-80 overflow-auto rounded-lg border border-border bg-surface-2 p-3 text-xs text-fg">{logs.lines.length ? logs.lines.join('\n') : t('svcapps.logsEmpty')}</pre>
                </div>
            )}
            {keysOpen && app && <KeysDialog app={app} base={base} onClose={() => setKeysOpen(false)} after={after} />}
        </div>
    );
}

function KeysDialog({ app, base, onClose, after }: { app: DomainServiceAppEntry; base: string; onClose: () => void; after: After }) {
    const { t } = useI18n();
    const [values, setValues] = useState<Record<string, string>>({});
    const [clear, setClear] = useState<string[]>([]);
    const [password, setPassword] = useState('');
    const [busy, setBusy] = useState(false);
    const submit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        setBusy(true);
        let res: Response | null = null;
        try {
            res = await fetch(base + '/secrets', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ secrets: values, clear, owner_password: password }) });
        } catch {
            res = null;
        }
        setBusy(false);
        if (await after(res)) {
            showToast('success', t('svcapps.keysSaved'));
            onClose();
        }
    };
    // A new administrator password must meet the rule; empty keeps the old one.
    const passwordWeak = password !== '' && !passwordAcceptable(password, 'service_app_owner');
    const changed = !passwordWeak && (Object.values(values).some((v) => v.trim() !== '') || clear.length > 0 || password !== '');
    return (
        <Dialog id="svcapps-keys" title={t('svcapps.keys')} icon={KeyRound} busy={busy} onDismiss={onClose} onSubmit={submit} noValidate
            actions={<><Button type="button" onClick={onClose} disabled={busy}>{t('common.cancel')}</Button><Button type="submit" variant="primary" loading={busy} disabled={!changed}>{t('svcapps.save')}</Button></>}>
            <div className="space-y-3">
                {(app.secrets ?? []).map((secret) => (
                    <Field key={secret.key} label={secret.label} htmlFor={'svcapps-key-' + secret.key}>
                        <PasswordInput id={'svcapps-key-' + secret.key} value={values[secret.key] ?? ''}
                            onChange={(value) => setValues((s) => ({ ...s, [secret.key]: value }))} />
                        <label className="mt-1 flex items-center gap-2 text-xs text-fg-muted">
                            <input type="checkbox" className="h-3.5 w-3.5 accent-primary" checked={clear.includes(secret.key)}
                                onChange={(e) => setClear((c) => (e.target.checked ? [...c, secret.key] : c.filter((k) => k !== secret.key)))} />
                            {t('svcapps.keyClear')}
                        </label>
                    </Field>
                ))}
                {app.id === 'n8n' && (
                    <Field label={t('svcapps.newOwnerPassword')} htmlFor="svcapps-new-owner" hint={t('svcapps.ownerHint')}>
                        <PasswordInput id="svcapps-new-owner" field="service_app_owner" maxLength={128} value={password} onChange={setPassword} />
                    </Field>
                )}
                <p className="text-xs text-fg-subtle">{t('svcapps.keyHint')}</p>
            </div>
        </Dialog>
    );
}
