import { useRef, useState } from 'react';
import { Copy, Eye, KeyRound } from 'lucide-react';
import { useMailRemoteWords } from '../i18n/mailRemote';
import { apiErrorText, readApiError } from '../lib/apiError';
import { passphraseURL, type RemotePlace } from '../lib/mailRemote';
import { useRemote } from '../lib/remote';
import { PasswordInput } from './PasswordInput';
import { Button, Dialog, Field, inputClass } from './ui';

// The passphrase of a remote place (23 Dec 2026), said before the first copy
// is sent: without it nobody can open the copies. Who manages the place can
// see it after their own password; it is held in this window only and gone
// when the window closes. Everybody else reads who holds it.
//
// Uzak yerin parolası: ilk kopyadan önce söylenir. Yeri yöneten kişi kendi
// parolasını yazarak görür; pencere kapanınca ekranda kalmaz.

const TWO_FACTOR_URL = '/api/v1/auth/2fa/status';
const decodeTwoFactor = (raw: unknown): boolean => {
    if (!raw || typeof raw !== 'object') throw new Error('shape');
    return (raw as { enabled?: unknown }).enabled === true;
};

function ShowPassphrase({ place, onClose }: { place: RemotePlace; onClose: () => void }) {
    const { t } = useMailRemoteWords();
    const twoFactor = useRemote(TWO_FACTOR_URL, decodeTwoFactor);
    // Not known: the field is there; the server says whether the code was needed.
    const askCode = twoFactor.remote.state !== 'known' || twoFactor.remote.value;
    const [password, setPassword] = useState('');
    const [code, setCode] = useState('');
    const [asking, setAsking] = useState(false);
    // A quick second press is not a second try of the password.
    const under = useRef(false);
    const [refused, setRefused] = useState('');
    const [passphrase, setPassphrase] = useState('');
    const [copied, setCopied] = useState<'yes' | 'failed' | null>(null);

    const ask = async () => {
        if (under.current || !password) return;
        under.current = true;
        setAsking(true);
        setRefused('');
        try {
            const res = await fetch(passphraseURL(place.id), {
                method: 'POST', cache: 'no-store', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ password, code: askCode ? code.trim() : '' }),
            });
            if (!res.ok) {
                setRefused(`${t('mrem.pass.failed')} ${apiErrorText(await readApiError(res), t)}`);
                return;
            }
            const shown = (await res.json() as { passphrase?: unknown }).passphrase;
            if (typeof shown !== 'string' || shown === '') throw new Error('shape');
            setPassphrase(shown);
        } catch {
            setRefused(`${t('mrem.pass.failed')} ${t('common.resultUnknown')}`);
        } finally {
            under.current = false;
            setPassword('');
            setCode('');
            setAsking(false);
        }
    };
    const copy = async () => {
        try {
            await navigator.clipboard.writeText(passphrase);
            setCopied('yes');
        } catch {
            setCopied('failed');
        }
    };

    if (passphrase) {
        return (
            <Dialog id="mail-passphrase" icon={KeyRound} title={t('mrem.pass.title', { place: place.name })} description={`${t('mrem.pass.why')} ${t('mrem.pass.keep')}`} onDismiss={onClose}
                actions={<Button type="button" variant="primary" onClick={onClose} className="max-sm:min-h-11">{t('mrem.pass.close')}</Button>}>
                <div className="flex flex-wrap items-start gap-2">
                    <code className="min-w-0 flex-1 basis-60 select-all break-all rounded-md bg-surface-2 px-3 py-2 font-mono text-sm text-fg" data-mail-passphrase="">{passphrase}</code>
                    <Button type="button" icon={Copy} onClick={() => void copy()} className="max-sm:min-h-11">{t('common.copy')}</Button>
                </div>
                {copied && <p role="status" className="mt-2 text-xs text-fg-muted">{t(copied === 'yes' ? 'mrem.pass.copied' : 'mrem.pass.copyFailed')}</p>}
            </Dialog>
        );
    }
    return (
        <Dialog id="mail-passphrase" icon={KeyRound} title={t('mrem.pass.title', { place: place.name })} description={t('mrem.pass.ask')} busy={asking} onDismiss={onClose}
            actions={<>
                <Button type="button" onClick={onClose} disabled={asking} className="max-sm:min-h-11">{t('rbak.cancel')}</Button>
                <Button type="button" variant="primary" icon={Eye} loading={asking} disabled={!password} onClick={() => void ask()} className="max-sm:min-h-11" data-mail-passphrase-ask="">{t('mrem.pass.confirm')}</Button>
            </>}>
            {/* No form of its own: the window can stand inside a schedule's form, which Enter must not send. */}
            <div className="space-y-3" onKeyDown={(event) => {
                if (event.key !== 'Enter' || !(event.target instanceof HTMLInputElement)) return;
                event.preventDefault();
                void ask();
            }}>
                <Field label={t('mrem.pass.password')} htmlFor="mail-passphrase-password">
                    <PasswordInput id="mail-passphrase-password" value={password} onChange={setPassword} autoComplete="current-password" disabled={asking} size="md" />
                </Field>
                {askCode && (
                    <Field label={t('mrem.pass.code')} htmlFor="mail-passphrase-code">
                        <input id="mail-passphrase-code" inputMode="numeric" autoComplete="one-time-code" maxLength={12} value={code} disabled={asking} onChange={(event) => setCode(event.target.value)} className={`${inputClass} field-sm`} />
                    </Field>
                )}
                {refused && <p role="alert" className="max-w-[60ch] text-sm text-danger">{refused}</p>}
            </div>
        </Dialog>
    );
}

export function MailPassphrase({ place }: { place: RemotePlace }) {
    const { t } = useMailRemoteWords();
    const [open, setOpen] = useState(false);
    return (
        <div className="flex items-start gap-2 rounded-lg border border-border-strong bg-surface-2 p-3 text-sm text-fg" data-mail-passphrase-note={place.id}>
            <KeyRound className="mt-0.5 h-4 w-4 shrink-0 text-fg-muted" aria-hidden="true" />
            <div className="min-w-0 space-y-1">
                <p className="font-medium [overflow-wrap:anywhere]">{t('mrem.pass.title', { place: place.name })}</p>
                <p className="max-w-[75ch]">{t('mrem.pass.why')} {t(place.manageable ? 'mrem.pass.keep' : 'mrem.pass.other')}</p>
                {place.manageable && <Button type="button" icon={Eye} onClick={() => setOpen(true)} className="max-sm:min-h-11" data-mail-passphrase-show="">{t('mrem.pass.show')}</Button>}
            </div>
            {open && <ShowPassphrase place={place} onClose={() => setOpen(false)} />}
        </div>
    );
}
