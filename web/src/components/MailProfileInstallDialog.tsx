import { useEffect, useRef, useState } from 'react';
import { DownloadCloud, RotateCw } from 'lucide-react';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { componentName } from '../lib/componentName';
import { mailProfileName } from '../lib/mailProfileText';
import { canonicalMailHostname, type MailHostnameIdentity, type ManagedMailProfile } from './ComponentOperation';
import type { ManagedService } from './ServiceList';
import { Button, Dialog } from './ui';

// The plan of a mail profile's direct install, continuation or repair on the Components page
// (ServiceList.tsx). It opens only while the server's guided setup is not ready; once it is, the
// in-place mail setup (MailSetupDialog.tsx) takes mail instead. Moved unchanged out of
// ServiceList.tsx on 17 Dec 2026 and fetched when it opens, so the Components route stays within
// its size budget.
// Bir posta profilinin doğrudan kurulum planı; yalnız sunucu kurulumu hazır değilken açılır.
// 17 Aralık 2026'da ServiceList.tsx'ten değiştirilmeden taşındı ve açılınca getirilir.
export function MailProfileInstallDialog({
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
