import { useEffect } from 'react';
import { useMailRemoteWords } from '../i18n/mailRemote';
import { decodeMailRemote, mailRemoteURL, type MailRemote } from '../lib/mailRemote';
import { useRemote } from '../lib/remote';
import { MailPassphrase } from './MailPassphrase';

// "Send the mail there too" in a new schedule of site backups (23 Dec 2026):
// ticked from the start, and offered only where it can be done - there is
// mail, the person may manage it, nothing is set for it yet and the system has
// the program. With it comes the sentence about the passphrase, since the
// first copy follows from this form.
//
// Yeni bir site yedeği zamanlamasındaki "Postaları da oraya gönder" seçeneği:
// baştan işaretlidir; yalnız yapılabildiği yerde sunulur.

/** Whether a new schedule offers to take the mail along. */
export const mailMayGoAlong = (view: MailRemote | null): boolean =>
    view !== null && view.mayManage && view.accounts > 0 && !view.plan && !view.every && view.engine.state !== 'unsupported';

export function MailAlong({ domainId, destination, on, onChange, disabled }: {
    /** null: every domain's mail (administrator). */
    domainId: number | null;
    destination: number;
    /** null until it is known whether the mail can go along. */
    on: boolean | null;
    onChange: (on: boolean) => void;
    disabled: boolean;
}) {
    const { t } = useMailRemoteWords();
    const read = useRemote(mailRemoteURL(domainId), decodeMailRemote);
    const view = read.remote.state === 'known' ? read.remote.value : null;
    const offered = mailMayGoAlong(view);
    useEffect(() => {
        if (offered && on === null) onChange(true);
    }, [offered, on]);
    if (!offered) return null;
    const place = view!.places.find((one) => one.id === destination);
    return (
        <div className="space-y-3" data-mail-along="">
            <label className="flex items-start gap-3">
                <input type="checkbox" className="mt-0.5 h-4 w-4 accent-primary" checked={on ?? true} disabled={disabled} onChange={(event) => onChange(event.target.checked)} />
                <span>
                    <span className="block text-sm font-medium text-fg">{t('mrem.along')}</span>
                    <span className="block max-w-[75ch] text-xs text-fg-subtle">{t('mrem.alongHint')}</span>
                </span>
            </label>
            {(on ?? true) && place && <MailPassphrase place={place} />}
        </div>
    );
}

export default MailAlong;
