import { useEffect, useRef } from 'react';
import { AlertTriangle, Info, Loader2, ShieldCheck } from 'lucide-react';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { useNavigate } from '../router';
import { invalidate, useRemote } from '../lib/remote';
import { startFollowing } from '../lib/visibleReads';
import { MAIL_VIRUS_URL, decodeMailVirus, mailVirusLimit } from '../lib/mailVirus';
import { followOperation } from '../lib/confirmAction';
import { flowSteps, sendWithSteps } from '../lib/requestProgress';
import { apiErrorText, readApiError } from '../lib/apiError';
import { useComponentOperation } from './ComponentOperation';
import { Button, Checking } from './ui';

// Whether mail is scanned for viruses, at the top of the mail server's page
// (23 Dec 2026). There is nothing to switch on: mail is scanned wherever an
// antivirus is installed. The notice says what is true now and, when mail is
// not scanned, the one next step. It follows the server by itself.
//
// Postaların virüse karşı taranıp taranmadığı. Açılıp kapatılacak bir şey
// yoktur; bildirim şu anki durumu ve gerekiyorsa tek sonraki adımı söyler ve
// kendiliğinden güncellenir.
export function MailVirusNotice() {
    const { t, locale } = useI18n();
    const navigate = useNavigate();
    const { startInstall, locked, operation } = useComponentOperation();
    const { remote, reading, retry } = useRemote(MAIL_VIRUS_URL, decodeMailVirus, { init: { cache: 'no-store' } });
    const latest = useRef(retry);
    latest.current = retry;
    useEffect(() => startFollowing(() => latest.current()), []);
    // An install, wherever it was started, may have changed the answer.
    const status = operation?.status;
    useEffect(() => {
        if (status === 'succeeded' || status === 'failed') void latest.current();
    }, [status, operation?.id]);

    if (remote.state === 'loading') return <Checking className="mb-4" label={t('mailvirus.checking')} />;
    const view = remote.state === 'known' ? remote.value : null;
    if (!view || view.state === 'unknown') {
        return (
            <Box tone="info" state="unknown">
                <p>{t('mailvirus.unread')}</p>
                {view?.detail && <p className="mt-1 break-words text-xs text-fg-muted">{t('mailvirus.unread.said', { detail: view.detail })}</p>}
                <Button className="mt-2" loading={reading} onClick={() => void retry()}>{t('mailvirus.retry')}</Button>
            </Box>
        );
    }
    if (view.state === 'no_mail_server') return null;

    const program = view.program ?? '';
    const component = view.component ?? '';
    const start = (action: 'start' | 'restart') => void followOperation({
        progressTitle: t(`opstep.service.${action}` as TranslationKey, { name: program }),
        action: async (report) => {
            try {
                const res = await sendWithSteps(report, [
                    ...flowSteps(t, 'service', ['check!']),
                    { id: 'action', label: t(`opstep.service.${action}` as TranslationKey, { name: program }) },
                    ...flowSteps(t, 'service', ['refresh']),
                ], t, `service.${component}`, (headers) => fetch('/api/v1/service/action', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json', ...headers },
                    body: JSON.stringify({ name: view.unit, action }),
                }));
                if (!res.ok) return { state: 'failed', reason: apiErrorText(await readApiError(res), t, 'mailvirus.start.failed') };
                return { state: 'done', message: t('mailvirus.start.done', { program }) };
            } catch {
                return { state: 'unknown', reason: t('common.resultUnknown') };
            } finally {
                invalidate('components');
                void latest.current();
            }
        },
    });
    const connect = () => void startInstall({ serviceId: component, name: program, checkInstalls: true });

    switch (view.state) {
        case 'scanning': {
            const limit = mailVirusLimit(view);
            return (
                <Box tone="quiet" state={view.state}>
                    <p>{t('mailvirus.scanning', { program })}</p>
                    <p className="mt-1">{t(limit.key, limit.vars)}</p>
                    {view.updater_off && <p className="mt-1 text-fg">{t('mailvirus.updater_off', { program, updater: view.updater_off })}</p>}
                </Box>
            );
        }
        case 'owner':
            return <Box tone="info" state={view.state}><p>{t('mailvirus.owner')}</p></Box>;
        case 'signatures':
        case 'starting':
            return <Box tone="busy" state={view.state}><p>{t(`mailvirus.${view.state}`, { program })}</p></Box>;
        case 'no_antivirus': {
            const total = (view.memory_mb / 1024).toLocaleString(locale === 'tr' ? 'tr-TR' : 'en-GB', { maximumFractionDigits: 1 });
            return (
                <Box tone="warning" state={view.state}>
                    <p>{view.memory_mb > 0 ? t('mailvirus.none', { total }) : t('mailvirus.none.memoryUnknown')}</p>
                    {view.memory_low && <p className="mt-1">{t('mailvirus.none.low')}</p>}
                    <Button className="mt-2" variant={view.memory_low ? 'secondary' : 'primary'} onClick={() => navigate('/components?component=clamav&install=')} data-mail-virus-act="install">{t('mailvirus.none.install')}</Button>
                </Box>
            );
        }
        case 'switched_off':
        case 'bridge_missing':
        case 'not_connected':
            return (
                <Box tone="warning" state={view.state}>
                    <p>{t(`mailvirus.${view.state}`, { program, packages: (view.missing_packages ?? []).join(', ') })}</p>
                    <Button className="mt-2" variant="primary" disabled={locked} onClick={connect} data-mail-virus-act="connect">{t('mailvirus.connect')}</Button>
                </Box>
            );
        default: {
            const known = view.reason === 'memory' || view.reason === 'repeated' || view.reason === 'silent';
            const action = view.reason === 'silent' ? 'restart' : 'start';
            return (
                <Box tone="warning" state="stopped">
                    <p>{t((known ? `mailvirus.stopped.${view.reason}` : 'mailvirus.stopped') as TranslationKey, { program })}</p>
                    <div className="mt-2 flex flex-wrap gap-2">
                        <Button variant="primary" disabled={locked} onClick={() => start(action)} data-mail-virus-act={action}>{t(`mailvirus.${action}`)}</Button>
                        <Button onClick={() => navigate(`/components/${component}`)}>{t('mailvirus.log', { program })}</Button>
                    </div>
                </Box>
            );
        }
    }
}

const TONES = {
    quiet: ['border-border bg-surface text-fg-muted', ShieldCheck, 'text-success'],
    info: ['border-border bg-surface text-fg', Info, 'text-fg-muted'],
    busy: ['border-border bg-surface text-fg', Loader2, 'text-primary motion-safe:animate-spin'],
    warning: ['border-warning/40 bg-warning/10 text-fg', AlertTriangle, 'text-warning'],
} as const;

function Box({ tone, state, children }: { tone: keyof typeof TONES; state: string; children: React.ReactNode }) {
    const [box, Icon, icon] = TONES[tone];
    return (
        <div role="status" className={`mb-4 flex gap-2 rounded-lg border px-3 py-2.5 text-sm ${box}`} data-mail-virus={state}>
            <Icon className={`mt-0.5 h-4 w-4 shrink-0 ${icon}`} aria-hidden="true" />
            <div className="min-w-0 max-w-[75ch] flex-1">{children}</div>
        </div>
    );
}
