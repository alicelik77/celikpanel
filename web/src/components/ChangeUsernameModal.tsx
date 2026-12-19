import { useEffect, useRef, useState, type FormEvent } from 'react';
import { UserRound } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { readApiError, type ApiError } from '../lib/apiError';
import { REQUEST_ID_HEADER, answerWasLost, newRequestId } from '../lib/requestIdentity';
import { Button, Dialog, ErrorBanner, Spinner, inputClass } from './ui';
import { PasswordInput } from './PasswordInput';
import type { TranslationKey } from '../i18n/en';

export const OWN_USERNAME_URL = '/api/v1/auth/username';
export const managedUsernameURL = (id: number) => `/api/v1/users/${id}/username`;

// How long a dialogue waits for the server's answer before it says that the
// result is not known yet (D-033: a wait has a bound). The server answers in
// well under a second; its own limit for the own change is 30 seconds.
// Diyaloğun sonucun henüz bilinmediğini söylemeden önce beklediği süre.
export const USERNAME_WAIT_MS = 20_000;

// A user name holds at most 32 characters (the creation rule, internal/auth).
const USERNAME_MAX = 32;

// The Panel's own word that the result is not known (D-029).
const OPEN_OUTCOMES = new Set(['REQUEST_OUTCOME_UNKNOWN', 'REQUEST_IN_PROGRESS']);

// The window's own sentence for a refusal that carries no code it knows, such
// as the 404 or 403 answered before the change is looked at (D-024): what
// happened, that nothing was changed, what to do. The server's own line goes
// under Details (ErrorBanner), never in its place.
// Penceredeki, bilinen bir kodu olmayan retlerin cümlesi; sunucunun satırı Ayrıntılar'dadır.
function refusalSentence(status: number): TranslationKey {
    if (status === 404) return 'account.username.refusedNotFound';
    if (status === 403) return 'account.username.refusedForbidden';
    return 'account.username.refusedOther';
}

// A panel account's user name is changed (19 December 2026). Two dialogues,
// one field:
//   - ChangeUsernameModal: the signed-in person's own name on My account, built
//     as the own email change (ChangeEmailModal.tsx): the current password is
//     asked, each press of Save is one action with one identity (D-029), the
//     wait is said and bounded, and every refusal is shown in its coded words.
//   - ManagedUsernameModal: an administrator's or reseller's change of an
//     account they manage, on Users. As the manager's password reset, no
//     password is asked.
// Save is offered only when the name differs from the current one; Cancel
// leaves everything as it was.
//
// Bir panel hesabının kullanıcı adı değiştirilir: kişinin kendi adı (mevcut
// parolayla) ve yöneticinin ya da bayinin yönettiği hesabın adı. Kaydet yalnız
// ad farklıyken açıktır; Vazgeç hiçbir şeyi değiştirmez.

function UsernameField({ value, onChange, disabled }: { value: string; onChange: (next: string) => void; disabled: boolean }) {
    const { t } = useI18n();
    return (
        <label className="block">
            <span className="mb-1 block text-sm font-medium text-fg">{t('account.username.new')}</span>
            <input
                type="text"
                name="username"
                value={value}
                onChange={(e) => onChange(e.target.value)}
                autoComplete="username"
                autoCapitalize="none"
                spellCheck={false}
                disabled={disabled}
                maxLength={USERNAME_MAX}
                aria-describedby="username-rule"
                className={`${inputClass} max-sm:min-h-11 field-md`}
                autoFocus
            />
            <span id="username-rule" className="mt-1 block text-xs text-fg-muted">{t('account.username.rule')}</span>
        </label>
    );
}

function CurrentName({ name }: { name: string }) {
    const { t } = useI18n();
    return (
        <p className="text-sm text-fg-muted">
            <span>{t('account.username.current')}: </span>
            <span className="break-all font-medium text-fg" data-current-username="">{name}</span>
        </p>
    );
}

export function ChangeUsernameModal({
    current,
    onClose,
    onChanged,
    onUnknown,
}: {
    /** The name as last read. */
    current: string;
    onClose: () => void;
    /** The server changed the name (its answer carries no name; read it again). */
    onChanged?: (name: string) => void;
    /** No answer arrived in time: the caller reads the name again. */
    onUnknown?: () => void;
}) {
    const { t } = useI18n();
    const [name, setName] = useState('');
    const [password, setPassword] = useState('');
    const [saving, setSaving] = useState(false);
    const [refusal, setRefusal] = useState<{ problem: ApiError; status: number } | null>(null);
    const [unknown, setUnknown] = useState(false);
    const alive = useRef(true);
    // The identity of a send whose result is not known, and its name.
    const pending = useRef<{ id: string; name: string } | null>(null);
    useEffect(() => () => {
        alive.current = false;
    }, []);

    const typed = name.trim();
    const ready = typed !== '' && typed !== current && password !== '' && !saving;

    const outcomeUnknown = () => {
        if (!alive.current) return;
        setUnknown(true);
        onUnknown?.();
    };

    const submit = async (event?: FormEvent) => {
        event?.preventDefault();
        if (!ready) return;
        setSaving(true);
        setRefusal(null);
        setUnknown(false);
        // After an unknown result the same name carries the same identity, so a
        // change the first arrival made is answered from it and never runs twice.
        if (pending.current?.name !== typed) pending.current = { id: newRequestId(), name: typed };
        const id = pending.current.id;
        const controller = new AbortController();
        const bound = setTimeout(() => controller.abort(), USERNAME_WAIT_MS);
        try {
            const res = await fetch(OWN_USERNAME_URL, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json', [REQUEST_ID_HEADER]: id },
                body: JSON.stringify({ username: typed, current_password: password }),
                signal: controller.signal,
            });
            if (res.ok) {
                pending.current = null;
                showToast('success', t('account.username.changed', { name: typed }));
                onChanged?.(typed);
                onClose();
                return;
            }
            if (answerWasLost(res)) {
                outcomeUnknown();
                return;
            }
            const problem = await readApiError(res);
            // REQUEST_IN_PROGRESS keeps the identity; REQUEST_OUTCOME_UNKNOWN is
            // final on the server, so the next Save is a new action.
            if (problem.code === 'REQUEST_OUTCOME_UNKNOWN') pending.current = null;
            if (problem.code && OPEN_OUTCOMES.has(problem.code)) {
                outcomeUnknown();
                return;
            }
            pending.current = null;
            if (!alive.current) return;
            setRefusal({ problem, status: res.status });
            if (problem.code === 'account_username_wrong_password') setPassword('');
        } catch {
            // The connection failed or the bound passed: whether the name was
            // saved is not known, and that is not a failure.
            outcomeUnknown();
        } finally {
            clearTimeout(bound);
            if (alive.current) setSaving(false);
        }
    };

    return (
        <Dialog
            id="change-username"
            icon={UserRound}
            width="sm"
            title={t('account.username.dialogTitle')}
            busy={saving}
            onDismiss={onClose}
            onSubmit={(event) => void submit(event)}
            noValidate
            actions={
                <>
                    <Button type="button" onClick={onClose} disabled={saving}>{t('common.cancel')}</Button>
                    <Button type="submit" variant="primary" icon={UserRound} loading={saving} disabled={!ready}>
                        {t('account.username.save')}
                    </Button>
                </>
            }
        >
            <div className="space-y-4">
                <CurrentName name={current} />
                <UsernameField value={name} onChange={setName} disabled={saving} />
                <label className="block">
                    <span className="mb-1 block text-sm font-medium text-fg">{t('account.username.password')}</span>
                    <PasswordInput
                        name="current-password"
                        value={password}
                        onChange={setPassword}
                        autoComplete="current-password"
                        disabled={saving}
                        className="max-sm:min-h-11"
                    />
                    <span className="mt-1 block text-xs text-fg-muted">{t('account.username.passwordHint')}</span>
                </label>
                {saving && (
                    <p role="status" className="flex items-start gap-2 text-sm text-fg-muted" data-username-saving="">
                        <Spinner size="xs" tone="current" />
                        <span>{t('account.username.saving')}</span>
                    </p>
                )}
                {unknown && !saving && (
                    <p role="status" className="rounded-lg border border-warning-mark/60 bg-warning-mark/20 px-3 py-2.5 text-sm text-fg" data-username-unknown="">
                        {t('account.username.outcomeUnknown')}
                    </p>
                )}
                {refusal && !saving && (
                    <div role="alert" data-username-refusal={refusal.problem.code ?? ''}>
                        <ErrorBanner error={refusal.problem} sentence={refusalSentence(refusal.status)} />
                    </div>
                )}
            </div>
        </Dialog>
    );
}

export function ManagedUsernameModal({
    account,
    onClose,
    onChanged,
}: {
    /** The account as the list last read it. */
    account: { id: number; username: string };
    onClose: () => void;
    /** The name was changed, or whether it was is not known: the list is read again. */
    onChanged: () => void;
}) {
    const { t } = useI18n();
    const [name, setName] = useState('');
    const [saving, setSaving] = useState(false);
    const [refusal, setRefusal] = useState<{ problem: ApiError; status: number } | null>(null);
    const [unknown, setUnknown] = useState(false);
    const alive = useRef(true);
    useEffect(() => () => {
        alive.current = false;
    }, []);

    const typed = name.trim();
    const ready = typed !== '' && typed !== account.username && !saving;

    const outcomeUnknown = () => {
        if (!alive.current) return;
        setUnknown(true);
        onChanged();
    };

    const submit = async (event?: FormEvent) => {
        event?.preventDefault();
        if (!ready) return;
        setSaving(true);
        setRefusal(null);
        setUnknown(false);
        const controller = new AbortController();
        const bound = setTimeout(() => controller.abort(), USERNAME_WAIT_MS);
        try {
            const res = await fetch(managedUsernameURL(account.id), {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username: typed }),
                signal: controller.signal,
            });
            if (res.ok) {
                showToast('success', t('users.renamed', { name: typed }));
                onChanged();
                onClose();
                return;
            }
            if (answerWasLost(res)) {
                outcomeUnknown();
                return;
            }
            const problem = await readApiError(res);
            if (!alive.current) return;
            setRefusal({ problem, status: res.status });
        } catch {
            // Nothing is sent again; the list is read so the person can look.
            outcomeUnknown();
        } finally {
            clearTimeout(bound);
            if (alive.current) setSaving(false);
        }
    };

    return (
        <Dialog
            id="managed-username"
            icon={UserRound}
            width="sm"
            title={t('users.rename.dialogTitle', { name: account.username })}
            description={t('users.rename.desc')}
            busy={saving}
            onDismiss={onClose}
            onSubmit={(event) => void submit(event)}
            noValidate
            actions={
                <>
                    <Button type="button" onClick={onClose} disabled={saving}>{t('common.cancel')}</Button>
                    <Button type="submit" variant="primary" icon={UserRound} loading={saving} disabled={!ready}>
                        {t('users.rename.save')}
                    </Button>
                </>
            }
        >
            <div className="space-y-4">
                <CurrentName name={account.username} />
                <UsernameField value={name} onChange={setName} disabled={saving} />
                {saving && (
                    <p role="status" className="flex items-start gap-2 text-sm text-fg-muted" data-username-saving="">
                        <Spinner size="xs" tone="current" />
                        <span>{t('users.rename.saving')}</span>
                    </p>
                )}
                {unknown && !saving && (
                    <p role="status" className="rounded-lg border border-warning-mark/60 bg-warning-mark/20 px-3 py-2.5 text-sm text-fg" data-username-unknown="">
                        {t('users.rename.outcomeUnknown')}
                    </p>
                )}
                {refusal && !saving && (
                    <div role="alert" data-username-refusal={refusal.problem.code ?? ''}>
                        <ErrorBanner error={refusal.problem} sentence={refusalSentence(refusal.status)} />
                    </div>
                )}
            </div>
        </Dialog>
    );
}
