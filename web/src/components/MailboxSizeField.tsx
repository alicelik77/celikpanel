import { useI18n } from '../i18n';
import { inputClass } from './ui';
import { gbToMb, type MailboxSizeDraft } from '../lib/mailboxSize';

// A mailbox's largest size, typed in GB, with "No limit" beside it (20 Dec
// 2026). When "No limit" is chosen the field is closed and one sentence says
// what that risks. Used by the create form, the size change in the list and
// the copy window's new mailboxes, so the three read alike.
//
// Posta kutusunun en büyük boyutu GB olarak; yanında "Sınır yok".

export function MailboxSizeField({ value, onChange, label, disabled = false, autoFocus = false, onEnter }: {
    value: MailboxSizeDraft; onChange: (next: MailboxSizeDraft) => void; label: string;
    disabled?: boolean; autoFocus?: boolean; onEnter?: () => void;
}) {
    const { t } = useI18n();
    const invalid = !value.noLimit && value.text.trim() !== '' && gbToMb(value.text) === null;
    return (
        <span className="block" data-mailbox-size={value.noLimit ? 'no-limit' : 'gb'}>
            <span className="flex flex-wrap items-center gap-2">
                <input type="text" inputMode="decimal" className={`${inputClass} field-xs`} value={value.noLimit ? '' : value.text}
                    disabled={disabled || value.noLimit} aria-label={label} aria-invalid={invalid || undefined} autoFocus={autoFocus}
                    onChange={(event) => onChange({ ...value, text: event.target.value })}
                    onKeyDown={(event) => { if (event.key === 'Enter' && onEnter) { event.preventDefault(); onEnter(); } }} />
                <span className="text-sm text-fg-muted">GB</span>
                <label className="flex items-center gap-1.5 text-sm text-fg">
                    <input type="checkbox" className="h-4 w-4" checked={value.noLimit} disabled={disabled}
                        onChange={(event) => onChange({ ...value, noLimit: event.target.checked })} />
                    {t('mail.size.noLimit')}
                </label>
            </span>
            {value.noLimit && <span className="mt-1 block max-w-md text-xs text-warning" data-mailbox-size-warning="">{t('mail.size.noLimitWarn')}</span>}
            {invalid && <span className="mt-1 block text-xs text-danger" role="alert">{t('mail.size.invalid')}</span>}
        </span>
    );
}
