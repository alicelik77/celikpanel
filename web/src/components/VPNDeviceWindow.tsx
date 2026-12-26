import { useEffect, useRef, useState, type ReactNode } from 'react';
import { CheckCircle2, Copy, Download, RefreshCw } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import type { ApiError } from '../lib/apiError';
import { startVisibleReads } from '../lib/visibleReads';
import { Button, Dialog, ErrorBanner, Spinner } from './ui';

// The window after a device was added: three steps for a phone (the code) or a
// computer (the file), and "Connected" once the server has seen the device.
//
// The settings hold the device's private key. They live only in this window's
// memory: never logged, never stored, never part of an address (the code is
// drawn here, not loaded as an image). Nothing but the window's own buttons
// closes it, so the settings cannot be lost by a stray press.
//
// Cihaz eklendikten sonraki pencere: telefon ya da bilgisayar için üç adım.
// Ayarlar cihazın özel anahtarını taşır; yalnız bu pencerenin belleğindedir.

export interface IssuedDevice {
    id: number;
    name: string;
    config: string;
    deliveryToken: string;
    /** The server knows that the settings arrived; without it the device is removed again. */
    acknowledged: boolean;
    ackError?: ApiError;
}

const READ_EVERY_MS = 5000;
const LATE_AFTER_MS = 3 * 60 * 1000;
const READ_TIMERS = {
    setInterval: (callback: () => void, ms: number) => setInterval(callback, ms) as unknown as number,
    clearInterval: (id: number) => clearInterval(id),
};

// A tablet that calls itself a Mac is told apart by its touch screen.
function onPhone(): boolean {
    if (typeof navigator === 'undefined') return false;
    const agent = navigator.userAgent ?? '';
    return /Android|iPhone|iPad|iPod/i.test(agent) || (/Macintosh/.test(agent) && navigator.maxTouchPoints > 1);
}

export function VPNDeviceWindow({ device, port, isAdmin, busy, wasSeen, onConfirmAgain, onClose }: {
    device: IssuedDevice;
    port: number;
    isAdmin: boolean;
    /** The confirmation is on its way. */
    busy: boolean;
    /** Has the server seen this device? It only reads. */
    wasSeen: (id: number) => Promise<boolean>;
    onConfirmAgain: () => void;
    onClose: () => void;
}) {
    const { t } = useI18n();
    const [on, setOn] = useState<'phone' | 'computer'>(() => (onPhone() ? 'phone' : 'computer'));
    const [link, setLink] = useState<'waiting' | 'late' | 'unread' | 'connected'>('waiting');
    // The page behind is covered: the keyboard starts in this window.
    const start = useRef<HTMLButtonElement>(null);
    useEffect(() => start.current?.focus(), []);
    const seen = useRef(wasSeen);
    seen.current = wasSeen;

    const id = device.id;
    const connected = link === 'connected';
    useEffect(() => {
        if (connected) return undefined;
        const since = Date.now();
        let gone = false;
        const stop = startVisibleReads(async () => {
            let next: 'waiting' | 'late' | 'unread' | 'connected';
            try {
                next = await seen.current(id) ? 'connected' : Date.now() - since >= LATE_AFTER_MS ? 'late' : 'waiting';
            } catch {
                next = 'unread';
            }
            if (!gone) setLink(next);
        }, READ_EVERY_MS, READ_TIMERS);
        return () => {
            gone = true;
            stop();
        };
    }, [id, connected]);

    const download = () => {
        const url = URL.createObjectURL(new Blob([device.config], { type: 'text/plain' }));
        const anchor = document.createElement('a');
        anchor.href = url;
        anchor.download = `${device.name.replace(/[^a-zA-Z0-9-]/g, '_')}.conf`;
        anchor.click();
        window.setTimeout(() => URL.revokeObjectURL(url), 0);
    };
    const copy = () => {
        void navigator.clipboard.writeText(device.config).then(
            () => showToast('success', t('vpn.copied')),
            () => showToast('error', t('vpn.copyFailed')),
        );
    };
    const file = (variant: 'primary' | 'secondary') => (
        <Button type="button" variant={variant} icon={Download} onClick={download} className="max-sm:min-h-11">{t('vpn.download')}</Button>
    );

    return (
        <Dialog
            id="vpn-device"
            width="xl"
            dismissible={false}
            title={t('vpn.ready', { name: device.name })}
            footerLead={(
                <div role="status" data-vpn-link={link} className="text-sm">
                    {connected ? (
                        <p className="flex items-center gap-2 font-semibold text-success">
                            <CheckCircle2 className="h-5 w-5 shrink-0" aria-hidden="true" />{t('vpn.connected')}
                        </p>
                    ) : (
                        <>
                            <p className="flex items-center gap-2 text-fg-muted">
                                <Spinner size="xs" label={t('vpn.waiting')} /><span aria-hidden="true">{t('vpn.waiting')}</span>
                            </p>
                            {link === 'unread' && <p className="mt-1 text-fg-muted">{t('vpn.waitingUnread')}</p>}
                            {link === 'late' && (
                                <p className="mt-1 text-fg">
                                    {t('vpn.late')} {isAdmin ? t('vpn.lateAdmin', { port: String(port) }) : t('vpn.lateOthers')}
                                </p>
                            )}
                        </>
                    )}
                </div>
            )}
            actions={(
                <>
                    {!device.acknowledged && device.ackError && (
                        <Button type="button" disabled={busy} onClick={onClose}>{t('vpn.closeUnconfirmed')}</Button>
                    )}
                    {!device.acknowledged && device.ackError ? (
                        <Button type="button" variant="primary" icon={RefreshCw} loading={busy} onClick={onConfirmAgain}>{t('vpn.retryDeliveryAck')}</Button>
                    ) : (
                        <Button type="button" disabled={!device.acknowledged} onClick={onClose}>{t('vpn.savedClose')}</Button>
                    )}
                </>
            )}
        >
            <div className="space-y-4">
                {device.ackError && (
                    <div className="space-y-2">
                        <ErrorBanner error={device.ackError} sentence="vpn.deliveryAckFailed" />
                        <p className="text-sm text-fg">{t('vpn.deliveryAckNext')}</p>
                    </div>
                )}
                <div className="inline-flex overflow-hidden rounded-lg border border-border-strong">
                    {(['computer', 'phone'] as const).map((which) => (
                        <button
                            key={which}
                            ref={on === which ? start : undefined}
                            type="button"
                            aria-pressed={on === which}
                            onClick={() => setOn(which)}
                            className={`px-4 py-2 text-sm font-semibold transition-colors max-sm:min-h-11 ${on === which ? 'bg-primary text-primary-fg' : 'bg-surface text-fg hover:bg-surface-2'}`}
                        >
                            {t(which === 'computer' ? 'vpn.onComputer' : 'vpn.onPhone')}
                        </button>
                    ))}
                </div>
                {on === 'phone' ? (
                    <div className="flex flex-wrap gap-6">
                        <ol className="min-w-0 flex-1 basis-64 space-y-4">
                            <Step n={1} title={t('vpn.phone1')}>{t('vpn.phone1Hint')}</Step>
                            <Step n={2} title={t('vpn.phone2')}>{t('vpn.phone2Hint')}</Step>
                            <Step n={3} title={t('vpn.step3Phone')}>{t('vpn.step3Hint')}</Step>
                        </ol>
                        <div className="w-60 max-w-full">
                            <SettingsCode text={device.config} label={t('vpn.qrAlt', { name: device.name })} failed={t('vpn.qrFailed')} />
                        </div>
                        <div className="basis-full space-y-2 text-sm text-fg-muted">
                            <p>{t('vpn.samePhone')}</p>
                            {file('secondary')}
                        </div>
                    </div>
                ) : (
                    <ol className="space-y-4">
                        <Step n={1} title={t('vpn.computer1')}>
                            {t('vpn.computer1Hint')}{' '}
                            <a href="https://www.wireguard.com/install/" target="_blank" rel="noopener noreferrer" className="font-medium text-primary underline">wireguard.com</a>
                        </Step>
                        <Step n={2} title={t('vpn.download2')}><span className="mt-1.5 block">{file('primary')}</span></Step>
                        <Step n={3} title={t('vpn.step3Computer')}>{t('vpn.step3ComputerHint')}</Step>
                    </ol>
                )}
                <p className="rounded-lg border border-warning-mark/50 bg-warning-mark/20 p-3 text-sm text-fg">{t('vpn.configOnce')}</p>
                <details className="text-sm">
                    <summary className="cursor-pointer text-fg-muted">{t('vpn.asText')}</summary>
                    <pre className="mt-2 whitespace-pre-wrap break-all rounded-lg bg-surface-2 p-3 font-mono text-xs text-fg">{device.config}</pre>
                    <div className="mt-2">
                        <Button type="button" icon={Copy} onClick={copy} className="max-sm:min-h-11">{t('vpn.copy')}</Button>
                    </div>
                </details>
            </div>
        </Dialog>
    );
}

function Step({ n, title, children }: { n: number; title: string; children: ReactNode }) {
    return (
        <li className="flex gap-3">
            <span aria-hidden="true" className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary text-sm font-semibold text-primary-fg">{n}</span>
            <div className="min-w-0 pt-0.5">
                <p className="font-semibold text-fg">{title}</p>
                <div className="text-sm text-fg-muted">{children}</div>
            </div>
        </li>
    );
}

// The settings as a code for the phone's camera, always dark on white.
function SettingsCode({ text, label, failed }: { text: string; label: string; failed: string }) {
    const [code, setCode] = useState<{ size: number; path: string } | 'failed' | null>(null);
    useEffect(() => {
        let gone = false;
        void import('qrcode')
            .then(({ default: QRCode }) => {
                const { modules } = QRCode.create(text, { errorCorrectionLevel: 'M' });
                let path = '';
                for (let y = 0; y < modules.size; y++) {
                    for (let x = 0; x < modules.size; x++) if (modules.get(y, x)) path += `M${x} ${y}h1v1h-1z`;
                }
                if (!gone) setCode({ size: modules.size, path });
            })
            .catch(() => { if (!gone) setCode('failed'); });
        return () => { gone = true; };
    }, [text]);
    if (code === 'failed') return <p role="alert" className="text-sm text-fg">{failed}</p>;
    if (!code) return <div className="flex aspect-square items-center justify-center rounded-lg border border-border bg-surface-2"><Spinner size="sm" /></div>;
    return (
        <svg
            role="img"
            aria-label={label}
            viewBox={`-3 -3 ${code.size + 6} ${code.size + 6}`}
            shapeRendering="crispEdges"
            className="block aspect-square w-full rounded-lg border border-border bg-white text-black"
        >
            <path d={code.path} fill="currentColor" />
        </svg>
    );
}
