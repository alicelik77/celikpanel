import { useEffect, useState } from 'react';
import { Clock } from 'lucide-react';
import { useRemote } from '../lib/remote';
import { useI18n } from '../i18n';
import type { SigninPause } from '../lib/api';
import { RECOVERY_MAIL_STATUS_URL, decodeAccountMailStatus } from '../lib/accountAccess';

// A sign-in the panel did not check (cmd/panel/signin_brake.go): why, in how
// many minutes to try again, and, where this server can email a reset link,
// the way in that needs no waiting. The answer is the same for a name that
// belongs to nobody, so nothing here says whether an account exists. Fetched
// when it is shown; its copy is screen copy (accountAccess).
//
// Panelin denetlemediği giriş: nedeni, kaç dakika sonra yeniden denenebileceği
// ve sunucu e-posta gönderebiliyorsa beklemeden girmenin yolu.
const words = {
    SIGNIN_BRAKED: ['acct.paused.brakedTitle', 'acct.paused.braked'],
    SIGNIN_ADDRESS_LIMIT: ['acct.paused.addressTitle', 'acct.paused.address'],
    SIGNIN_BUSY: ['acct.paused.busyTitle', 'acct.paused.busy'],
} as const;

function ByMail({ onReset }: { onReset: () => void }) {
    const { t } = useI18n();
    const { remote } = useRemote(RECOVERY_MAIL_STATUS_URL, decodeAccountMailStatus);
    if (remote.state !== 'known' || !remote.value.available) return null;
    return (
        <div className="space-y-2 border-t border-border pt-2" data-signin-paused-mail="">
            <p>{t('acct.paused.mail')}</p>
            <button type="button" onClick={onReset} className="font-medium text-primary hover:underline">
                {t('acct.paused.mailOpen')}
            </button>
        </div>
    );
}

export function SigninPaused({ pause, onReset, onBack }: { pause: SigninPause; onReset: () => void; onBack?: () => void }) {
    const { t } = useI18n();
    const [now, setNow] = useState(Date.now);
    useEffect(() => {
        setNow(Date.now());
        const timer = setInterval(() => setNow(Date.now()), 1000);
        return () => clearInterval(timer);
    }, [pause]);
    const left = Math.ceil((pause.until - now) / 60_000);
    const [title, body] = words[pause.code];
    return (
        <div role="alert" className="space-y-2 rounded-lg border border-warning-mark/60 bg-warning-mark/20 px-3 py-2.5 text-sm text-fg" data-signin-paused={pause.code}>
            <p className="flex items-center gap-2 font-medium">
                <Clock className="h-4 w-4 shrink-0" aria-hidden="true" />
                {t(title)}
            </p>
            <p>{t(body)}</p>
            {left <= 0 ? <p className="font-medium">{t('acct.paused.now')}</p>
                : pause.code !== 'SIGNIN_BUSY' && <p className="font-medium">{t('acct.paused.wait').replace('{n}', String(left))}</p>}
            {pause.code === 'SIGNIN_BRAKED' && <ByMail onReset={onReset} />}
            {onBack && (
                <button type="button" onClick={onBack} className="block font-medium text-primary hover:underline">
                    {t('acct.forgot.back')}
                </button>
            )}
        </div>
    );
}
