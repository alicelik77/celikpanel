import { Suspense, lazy, useEffect, useId, useMemo, useState, type ReactNode } from 'react';
import { ChevronDown, Save } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { Button, Checking, CouldNotCheck, FormSection, RemoteGate, ResultUnknown, inputClass } from './ui';
import { useHostingCapabilities } from '../lib/hostingCapabilities';
import { apiErrorText, readApiError } from '../lib/apiError';
import { lastKnown, useRemote } from '../lib/remote';
import { useLostAnswer } from '../lib/lostAnswer';
import { supportFor, useSupportTable } from '../lib/supportTable';
import { SupportLine, supportConfirmation } from './SupportMark';
import { OfferedVersionNote } from './OfferedVersionsCard';
import { isOffered, useOfferedVersions } from '../lib/offeredVersions';
import { confirmAction } from '../lib/confirmAction';
import { followRequestProgress, phpVersionSteps, resumeRequestProgress } from '../lib/requestProgress';
import { useDraft, type Draft } from './kit/save/draft';
import { ChangedMark, SaveBar, ServerMovedNote, changedRowClass } from './kit/save/SaveBar';
import { useLeaveGuard } from './kit/save/leaveGuard';
import { useSaveWords } from './kit/save/words';
import { colon } from '../lib/decimal';

// alpha.128: the site's PHP values within its limits, a chunk of its own.
const SitePHPLimits = lazy(() => import('./SitePHPLimits').then((module) => ({ default: module.SitePHPLimits })));

interface DomainPHPSettingsProps {
    domainId: number;
    domainName: string;
    currentVersion: string;
    onVersionChange: (version: string) => void;
    readOnly?: boolean;
    isAdditionalUser?: boolean;
    /** alpha.128: the process manager's details are the administrator's. */
    isAdmin?: boolean;
}

interface PoolConfig {
    pm: string;
    pm_max_children: number;
    pm_start_servers: number;
    pm_min_spare_servers: number;
    pm_max_spare_servers: number;
    user: string;
    group: string;
}

interface PHPSettings {
    php_version: string;
    pool_name: string;
    /** Absent when the server has no pool to show for this domain. */
    pool_config: PoolConfig | null;
    /** The tenant-safe list a team member may pick from. */
    availableVersions: string[];
    /** R3a: the site's PHP runs in a service of its own; its version can be applied again. */
    ownService: boolean;
    /** R3a part 6: that service is not running now (its fix: Apply). */
    ownServiceStopped: boolean;
    /** R3a part 6: its name, sent to an administrator only. */
    ownServiceUnit: string;
}

const poolFields: (keyof PoolConfig)[] = ['pm', 'pm_max_children', 'pm_start_servers', 'pm_min_spare_servers', 'pm_max_spare_servers', 'user', 'group'];

// The pool as the form holds it: every value as typed (alpha.132). A form
// whose numbers are whole numbers and whose names are filled in can be saved.
// Havuz, formun tuttuğu biçimde: her değer yazıldığı gibi.
type PoolForm = Record<keyof PoolConfig, string>;
const poolNumbers: (keyof PoolConfig)[] = ['pm_max_children', 'pm_start_servers', 'pm_min_spare_servers', 'pm_max_spare_servers'];
const poolValid = (form: PoolForm) =>
    ['dynamic', 'static', 'ondemand'].includes(form.pm) &&
    poolNumbers.every((name) => /^\d{1,6}$/.test(form[name].trim())) &&
    Number(form.pm_max_children) >= 1 &&
    form.user.trim() !== '' && form.group.trim() !== '';

const phpVersionPattern = /^[0-9]{1,2}\.[0-9]{1,2}$/;

function parseAvailablePHPVersions(value: unknown): string[] {
    if (!Array.isArray(value)) return [];

    const parsed: string[] = [];
    const seen = new Set<string>();
    for (const item of value) {
        if (typeof item !== 'string' || !phpVersionPattern.test(item)) return [];
        if (seen.has(item)) continue;
        seen.add(item);
        parsed.push(item);
    }
    return parsed;
}

// The PHP settings of one domain, as its own address answers. An answer
// without the version is not the contract; a pool that is present is taken as
// the server wrote it, and no field of it is filled in here.
// Bir alan adının PHP ayarları, kendi adresinin yanıtladığı gibi. Sürümü
// taşımayan yanıt sözleşme değildir; var olan havuz sunucunun yazdığı gibi
// alınır ve hiçbir alanı burada doldurulmaz.
function decodePHPSettings(raw: unknown): PHPSettings {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    const body = raw as Record<string, unknown>;
    if (typeof body.php_version !== 'string') throw new Error('field');
    const pool = body.pool_config;
    if (pool !== undefined && pool !== null && (typeof pool !== 'object' || Array.isArray(pool))) throw new Error('pool');
    return {
        php_version: body.php_version,
        pool_name: typeof body.pool_name === 'string' ? body.pool_name : '',
        pool_config: (pool as PoolConfig | null | undefined) ?? null,
        availableVersions: parseAvailablePHPVersions(body.available_versions),
        ownService: body.own_service === true,
        ownServiceStopped: body.own_service === true && body.own_service_stopped === true,
        ownServiceUnit: typeof body.own_service_unit === 'string' && /^celikphp-[0-9]+$/.test(body.own_service_unit) ? body.own_service_unit : '',
    };
}

export function DomainPHPSettings({
    domainId,
    domainName,
    currentVersion,
    onVersionChange,
    readOnly = false,
    isAdditionalUser = false,
    isAdmin = false,
}: DomainPHPSettingsProps) {
    const { t, locale } = useI18n();
    const say = useSaveWords();
    // alpha.107 (D-038 §5, §14): each version's security support, from the
    // dated table; the customer sees the mark of their own site's version.
    const support = useSupportTable();
    // alpha.108 (D-038 §14): whether the site's version is still offered to
    // customers; a hidden one is kept, and the page says so.
    const offered = useOfferedVersions();
    const [saving, setSaving] = useState(false);
    // The version picked here and not applied yet; null until the person picks.
    // Burada seçilip henüz uygulanmamış sürüm; kişi seçene dek null.
    const [picked, setPicked] = useState<string | null>(null);
    // alpha.132: a picked version not applied yet is a change on this page:
    // leaving asks first.
    // Seçilip uygulanmamış sürüm bu sayfada bir değişikliktir; çıkarken sorulur.
    useLeaveGuard(picked !== null && picked !== currentVersion ? 1 : 0);
    // Only versions that actually exist on this host — a hard-coded "8.3" on
    // a server without PHP was a settings page for a ghost. The current
    // version stays selectable even if its tree vanished (honest state).
    //
    // An administrator's list is the server's capabilities, read once and
    // shared (lib/hostingCapabilities.ts): while it is being checked, or could
    // not be checked, only the current version is listed and the screen says
    // which of the two it is. A team member's list is the tenant-safe
    // available_versions that arrive with this domain's own settings; the
    // server-wide inventory is never read for them. Those versions exist only
    // for a known answer of this domain's own address, so nothing of another
    // domain's answer is carried over.
    // Yalnız bu makinede gerçekten var olan sürümler — PHP'siz sunucuda sabit
    // "8.3", hayalete ayar sayfasıydı. Mevcut sürüm, ağacı kaybolsa bile
    // seçilebilir kalır (dürüst durum). Yöneticinin listesi sunucunun
    // yetenekleridir; kontrol edilirken ya da edilemediğinde yalnız geçerli
    // sürüm listelenir ve ekran hangisi olduğunu söyler. Ekip üyesinin listesi
    // bu alan adının kendi ayarlarıyla gelen available_versions'tır; yalnız bu
    // alan adının kendi adresinin bilinen yanıtı için vardır.
    const capabilities = useHostingCapabilities({ enabled: !isAdditionalUser });
    const settings = useRemote(`/api/v1/domains/${domainId}/php`, decodePHPSettings);
    const teamVersions = settings.remote.state === 'known' ? settings.remote.value.availableVersions : [];
    const versions = isAdditionalUser
        ? teamVersions
        : capabilities.remote.state === 'known' ? capabilities.remote.value.php_versions : [];
    const answer = useLostAnswer(() => settings.retry());
    // A change is sent only for settings the server sent and is not being
    // asked about again.
    // Değişiklik yalnız sunucunun gönderdiği ve yeniden sorulmayan ayarlar
    // için gönderilir.
    const settled = settings.remote.state === 'known' && !settings.reading && !answer.holding;
    const selectedVersion = picked ?? (settings.remote.state === 'known' ? settings.remote.value.php_version : currentVersion);
    // alpha.132: the pool is a draft over the pool last read; nothing is
    // sent until Save. A save whose answer was lost keeps it, and the pool
    // read again decides (useDraft drops what the server now holds).
    // Havuz, son okunan havuzun üzerindeki taslaktır; Kaydet'e dek gönderilmez.
    const knownPool = lastKnown(settings.remote)?.value.pool_config ?? null;
    const poolKnown = useMemo<PoolForm | null>(() => (knownPool
        ? Object.fromEntries(poolFields.map((name) => [name, String(knownPool[name] ?? '')])) as PoolForm
        : null), [knownPool]);
    const pool = useDraft(poolKnown);
    const resetPool = pool.reset;
    useEffect(() => resetPool(), [domainId, resetPool]);
    // The "Advanced" fold (owner, 13 Dec 2026): the limits' rarely needed
    // parts are drawn into it from their own chunk; what they hold and how
    // many of their changes are not saved is told here.
    // "Gelişmiş" katlaması: sınırların seyrek gereken kısımları içine çizilir.
    const [foldBody, setFoldBody] = useState<HTMLDivElement | null>(null);
    const [limitsFold, setLimitsFold] = useState({ shown: false, changes: 0 });

    // R3a: a site whose PHP runs in a service of its own can apply the version
    // it already has again: that service is set up again where a part of it
    // is missing (the way on when the page says it is gone).
    // Kendi PHP hizmeti olan site mevcut sürümünü yeniden uygulayabilir.
    const ownService = settings.remote.state === 'known' && settings.remote.value.ownService;
    const again = selectedVersion === currentVersion;
    const handleVersionChange = async () => {
        if (readOnly || !settled || (again && !ownService)) return;
        if (isAdditionalUser && !versions.includes(selectedVersion)) return;
        // A version that no longer receives security fixes asks its own
        // confirmation, and the server is told it was confirmed.
        const unsupported = again ? '' : supportConfirmation(t, locale, support, 'php', selectedVersion, 'choose');
        await confirmAction({ message: unsupported || (again ? t('php.reapplyConfirm', { version: selectedVersion }) : t('php.changeConfirm', { from: currentVersion, to: selectedVersion })),
            progressTitle: t('opstep.php.title', { name: domainName, version: selectedVersion }),
            action: async (report) => {
                setSaving(true);
                // The server's own steps, read while the request runs (alpha.127).
                const progress = followRequestProgress(report, phpVersionSteps(t, selectedVersion), t, `php.${domainId}`, { version: selectedVersion });
                try {
                    const res = await answer.send(`/api/v1/domains/${domainId}/php`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json', ...progress.headers },
                        body: JSON.stringify({ php_version: selectedVersion, ...(unsupported ? { confirm_unsupported: true } : {}) }),
                    }, {
                        // The settings read again name the version the domain runs. If
                        // it is the picked one, the pick is done; if not, it stays
                        // picked and the notice says it is not shown as saved.
                        // Yeniden okunan ayarlar alan adının sürümünü söyler. Seçilen
                        // sürümse seçim tamamdır; değilse seçili kalır.
                        shows: (read) => (read[0].value as PHPSettings).php_version === selectedVersion,
                        made: () => {
                            onVersionChange(selectedVersion);
                            setPicked(null);
                        },
                    });
                    progress.settle(res);
                    if (!res) return;
                    if (!res.ok) {
                        showToast('error', apiErrorText(await readApiError(res), t, 'php.changeFailed'));
                        setPicked(null);
                        return;
                    }
                    // R3a fix round: what the site's own PHP service adds (a file
                    // kept as changed on the server, its limits not confirmed, a
                    // service that stays stopped, a running service the web server
                    // could not reach, restarted once); an older panel sends none.
                    // The success answer is always the handler's JSON object.
                    const ownBody = (await res.clone().json()) as { own_service?: string; own_service_why?: string } | null;
                    const own = ownBody?.own_service;
                    const ownKey = own === 'kept' ? 'php.reappliedKept' : own === 'limits_unconfirmed' ? 'php.reappliedUnconfirmed' : own === 'stopped' ? 'php.changedStopped' : own === 'restarted' ? 'php.reappliedRestarted' : own === 'drop_in' ? 'php.reappliedDropIn' : null;
                    // Fifth fix round (SF-b): what failed, when the panel says it (administrators only).
                    const why = typeof ownBody?.own_service_why === 'string' && ownBody.own_service_why ? ` ${t('php.limitsWhy', { reason: ownBody.own_service_why })}` : '';
                    showToast(own === 'limits_unconfirmed' || own === 'stopped' || own === 'drop_in' ? 'warning' : 'success',
                        t(ownKey ?? (again ? 'php.reapplied' : 'php.changed'), { version: selectedVersion, why }));
                    answer.settle();
                    onVersionChange(selectedVersion);
                    setPicked(null);
                    await settings.retry();
                } finally {
                    progress.settle(null);
                    setSaving(false);
                }
            },
        });
    };

    // A version change this tab sent and the page reloaded during: the locked
    // window reopens at the server's step (reads only).
    // Sayfa yenilenirken süren sürüm değişikliği yeniden izlenir.
    useEffect(() => {
        resumeRequestProgress({
            key: `php.${domainId}`, labels: (kept) => phpVersionSteps(t, kept.version ?? ''), t,
            progressTitle: (kept) => t('opstep.php.title', { name: domainName, version: kept.version ?? '' }), refusedSentence: 'php.changeFailed',
            ended: () => { void settings.retry(); },
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [domainId]);

    const handleSavePool = () => void pool.save(async (_changes, values) => {
        if (readOnly || !settled || !poolValid(values)) return 'refused';
        const sent: PoolConfig = {
            pm: values.pm,
            pm_max_children: Number(values.pm_max_children),
            pm_start_servers: Number(values.pm_start_servers),
            pm_min_spare_servers: Number(values.pm_min_spare_servers),
            pm_max_spare_servers: Number(values.pm_max_spare_servers),
            user: values.user.trim(),
            group: values.group.trim(),
        };
        const res = await answer.send(`/api/v1/domains/${domainId}/php/pool`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ version: currentVersion, pool_config: sent }),
        }, {
            // The pool read again either holds every value as it was sent,
            // or it does not; the draft keeps what is not held.
            // Yeniden okunan havuz her değeri ya gönderildiği gibi tutar ya da tutmaz.
            shows: (read) => {
                const now = (read[0].value as PHPSettings).pool_config;
                if (!now) return null;
                return poolFields.every((name) => String(now[name]) === String(sent[name]));
            },
        });
        if (!res) return 'unknown';
        if (!res.ok) {
            showToast('error', apiErrorText(await readApiError(res), t, 'php.poolFailed'));
            return 'refused';
        }
        showToast('success', t('php.poolSaved'));
        answer.settle();
        await settings.retry();
        return 'saved';
    });

    return (
        <RemoteGate
            remote={settings.remote}
            checking={t('php.checking')}
            failed={t('php.unknown')}
            onRetry={() => void settings.retry()}
            busy={settings.reading}
        >
            {(shown) => {
                const pc = shown.value.pool_config ? pool.values : null;
                const pending = selectedVersion !== currentVersion;
                const displayedVersions = currentVersion && !versions.includes(currentVersion)
                    ? [currentVersion, ...versions]
                    : versions;
                const canSave = settled && !shown.stale;
                return (
                    <div>
                        <ResultUnknown answer={answer} className="mb-4" />
                        {/* The part's own heading says "PHP settings" with one short line
                            (owner, 13 Dec 2026): the version follows as a labelled field,
                            not as a second heading.
                            Parçanın başlığı tektir; sürüm etiketli bir alandır. */}
                        <div className="space-y-3 border-b border-border pb-5" data-php-version="">
                            <div>
                                <label htmlFor={`php-version-${domainId}`} className="block text-sm font-medium text-fg">{t('php.version')}</label>
                                {pending && <p className="mt-0.5 text-xs text-fg-muted">{t(shown.value.ownService ? 'php.reloadWarningOwn' : 'php.reloadWarning')}</p>}
                            </div>
                            {/* R3a part 6: a site whose PHP runs in a service of its own; the
                                problem and its fix (Apply, beside it) together; the service's
                                name and commands for an administrator only. */}
                            {shown.value.ownServiceStopped && (
                                <p role="alert" className="mb-2 rounded-lg border border-danger/30 bg-danger/10 px-3 py-2 text-sm text-danger" data-own-php-stopped="">{t('php.ownStopped')}</p>
                            )}
                            <div className="flex gap-2">
                                <select
                                    id={`php-version-${domainId}`}
                                    value={selectedVersion}
                                    onChange={(e) => setPicked(e.target.value)}
                                    disabled={readOnly || (isAdditionalUser && versions.length === 0)}
                                    className={`${inputClass} field-lg`}
                                >
                                    {displayedVersions.map((v) => {
                                        const mark = supportFor(support, 'php', v);
                                        const note = mark.status === 'unsupported' ? ` — ${t('life.support.badge.unsupported')}` : mark.status === 'ends_soon' ? ` — ${t('life.support.badge.ends_soon', { until: mark.until ?? '' })}` : '';
                                        return (
                                            <option key={v} value={v}>
                                                PHP {v}{note}
                                            </option>
                                        );
                                    })}
                                </select>
                                <Button
                                    variant="primary"
                                    icon={Save}
                                    onClick={handleVersionChange}
                                    disabled={readOnly || saving || !canSave || (!pending && !shown.value.ownService) || (isAdditionalUser && !versions.includes(selectedVersion))}
                                    loading={saving}
                                >
                                    {saving ? t('php.applying') : t('php.apply')}
                                </Button>
                            </div>
                            {shown.value.ownService && (
                                <p className="mt-2 text-xs text-fg-muted" data-own-php="">
                                    {t('php.own')}
                                    {shown.value.ownServiceUnit && <>{' '}{t('php.ownAdmin', {
                                        unit: shown.value.ownServiceUnit,
                                        status: `sudo systemctl status ${shown.value.ownServiceUnit}`,
                                        journal: `sudo journalctl -u ${shown.value.ownServiceUnit}`,
                                    })}</>}
                                </p>
                            )}
                            <SupportLine table={support} component="php" version={selectedVersion} />
                            {offered && (
                                <OfferedVersionNote component="php" version={currentVersion} offered={isOffered(offered, 'php', currentVersion)} restricted={offered.restricted} />
                            )}
                            {/* A line of its own height under the picker, so the form
                                below does not move when the versions arrive.
                                Seçicinin altında kendi yüksekliği olan satır; sürümler
                                gelince alttaki form yerinden oynamaz. */}
                            {!isAdditionalUser && (
                                <div className="min-h-5">
                                    {capabilities.remote.state === 'loading' && <Checking label={t('php.checkingVersions')} />}
                                    {capabilities.remote.state === 'unknown' && (
                                        <CouldNotCheck
                                            text={t('php.versionsUnknown')}
                                            onRetry={() => void capabilities.retry()}
                                            busy={capabilities.reading}
                                        />
                                    )}
                                </div>
                            )}
                        </div>

                        {!pending && (
                            <Suspense fallback={<Checking label={t('php.checking')} />}>
                                <SitePHPLimits domainId={domainId} domainName={domainName} readOnly={readOnly} advanced={foldBody} onAdvanced={setLimitsFold} />
                            </Suspense>
                        )}
                        <AdvancedFold
                            hidden={!isAdmin && (pending || !limitsFold.shown)}
                            changes={(pending ? 0 : limitsFold.changes) + (isAdmin ? pool.count : 0)}
                        >
                        <div ref={setFoldBody} />
                        {isAdmin && (
                        <FormSection title={t('limits.php.poolAdmin')} description={`PHP-FPM${colon()}${shown.value.pool_name}`}>
                            {pending ? (
                                <div className="rounded-lg border border-warning-mark/60 bg-warning-mark/20 p-4">
                                    <p className="text-sm font-medium text-fg">{t('php.applyFirst')}</p>
                                    <p className="mt-0.5 text-xs text-fg-muted">{t('php.applyFirstHint')}</p>
                                </div>
                            ) : pc ? (
                                // The fields hold the server's values with the
                                // unsaved changes over them; a changed one is marked.
                                // Alanlar sunucunun değerlerini ve üzerindeki
                                // kaydedilmemiş değişiklikleri tutar.
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <PoolField name="pm" label={t('php.pmMode')} draft={pool}>
                                        <select id="php-pool-pm" value={pc.pm} disabled={readOnly || pool.saving} onChange={(e) => pool.set('pm', e.target.value)} className={`${inputClass} field-sm`}>
                                            <option value="dynamic">dynamic</option>
                                            <option value="static">static</option>
                                            <option value="ondemand">ondemand</option>
                                        </select>
                                    </PoolField>
                                    {([
                                        ['pm_max_children', 'php.maxChildren'],
                                        ['pm_start_servers', 'php.startServers'],
                                        ['pm_min_spare_servers', 'php.minSpare'],
                                        ['pm_max_spare_servers', 'php.maxSpare'],
                                        ['user', 'php.user'],
                                        ['group', 'php.group'],
                                    ] as const).map(([name, label]) => (
                                        <PoolField key={name} name={name} label={t(label)} draft={pool}>
                                            <input
                                                id={`php-pool-${name}`}
                                                type={poolNumbers.includes(name) ? 'number' : 'text'}
                                                value={pc[name]}
                                                readOnly={readOnly}
                                                disabled={pool.saving}
                                                onChange={(e) => pool.set(name, e.target.value)}
                                                className={`${inputClass} ${poolNumbers.includes(name) ? 'field-xs' : 'field-md'}`}
                                            />
                                        </PoolField>
                                    ))}
                                </div>
                            ) : (
                                <p className="text-sm text-fg-muted">{t('php.poolUnavailable')}</p>
                            )}
                            {!readOnly && (
                                <SaveBar
                                    count={pool.count}
                                    saving={pool.saving}
                                    blockedBy={
                                        answer.holding || !canSave
                                            ? say('stale')
                                            : pending
                                                ? t('php.applyFirst')
                                                : pool.values && !poolValid(pool.values)
                                                  ? t('php.poolInvalid')
                                                  : undefined
                                    }
                                    onSave={handleSavePool}
                                    onDiscard={pool.reset}
                                />
                            )}
                        </FormSection>
                        )}
                        </AdvancedFold>
                    </div>
                );
            }}
        </RemoteGate>
    );
}

// The one "Advanced" line of the PHP part (owner, 13 Dec 2026): closed by
// default. What it holds stays drawn and is only hidden, so nothing is read
// again and no change in it is lost. While it holds changes that are not
// saved it is open, its line says how many and it offers no Close: an
// unsaved change is never hidden.
// Tek "Gelişmiş" satırı: varsayılan kapalı; içindekiler çizili kalır, yalnız
// gizlenir. Kaydedilmemiş değişiklik varken açıktır, satırı kaç tane
// olduğunu söyler ve kapatılamaz.
function AdvancedFold({ hidden, changes, children }: { hidden: boolean; changes: number; children: ReactNode }) {
    const { t } = useI18n();
    const say = useSaveWords();
    const [opened, setOpened] = useState(false);
    const body = useId();
    const open = opened || changes > 0;
    return (
        <section hidden={hidden} className="pt-5" data-php-advanced={open ? 'open' : 'closed'}>
            <h3 className="text-sm font-semibold text-fg">
                {changes > 0 ? (
                    <span className="flex flex-wrap items-baseline gap-x-2">
                        {t('domain.section.advanced')}
                        <span className="text-xs font-normal text-fg-muted" data-php-advanced-changes={changes}>
                            {say(changes === 1 ? 'partLostOne' : 'partLost', { n: changes })}
                        </span>
                    </span>
                ) : (
                    <button
                        type="button"
                        aria-expanded={open}
                        aria-controls={body}
                        onClick={() => setOpened(!opened)}
                        className="inline-flex items-center gap-1 rounded text-primary hover:text-primary-hover focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                        data-php-advanced-toggle=""
                    >
                        {t('domain.section.advanced')}
                        <ChevronDown className={`h-4 w-4 transition-transform ${open ? 'rotate-180' : ''}`} aria-hidden="true" />
                    </button>
                )}
            </h3>
            <div id={body} hidden={!open} className="mt-3">{children}</div>
        </section>
    );
}

// One field of the pool: its label, marked when changed, and the server's
// value beside it when the server changed it while it was being edited.
// Havuzun bir alanı: değiştiyse işaretli etiketi.
function PoolField({ name, label, draft, children }: {
    name: keyof PoolConfig; label: string; draft: Draft<PoolForm>; children: React.ReactNode;
}) {
    const changed = draft.isChanged(name);
    return (
        <div className={`-mx-2 rounded-r px-2 py-1 ${changed ? changedRowClass : ''}`}>
            <label htmlFor={`php-pool-${name}`} className="mb-1 block text-sm font-medium text-fg-muted">
                {label}
                {changed && draft.base && <ChangedMark from={draft.base[name]} to={draft.values?.[name] ?? ''} />}
            </label>
            {children}
            {draft.isMoved(name) && draft.base && (
                <ServerMovedNote value={draft.base[name]} onTake={() => draft.take(name)} />
            )}
        </div>
    );
}
