import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Check, KeyRound } from 'lucide-react';
import { useI18n } from '../../i18n';
import { dbManagerPasswordTranslation, type DbManagerPasswordKey } from '../../i18n/dbManagerPassword';
import { decodeDbmState, type DbmState } from '../../lib/dbManagerState';
import { REQUEST_ID_HEADER, newRequestId } from '../../lib/requestIdentity';
import { PasswordInput } from '../PasswordInput';
import { Button, Checking, Dialog } from '../ui';
import { DbmStateLine } from './DBManagerStatus';

// "Enter current password" (design G.3, 13 December 2026): the panel's own window for a database user whose password
// the panel does not keep. One password field (show and hide only), the action disabled until something is typed with
// the reason beside it, and while the panel checks: the window is locked (no Escape, no backdrop, no second press) and
// says its step. The panel signs in to the database as the user and keeps the password only if the database accepts
// it; nothing on the database server changes. One request per press, never repeated by a read; the typed password
// leaves the window's memory when it is sent. A refusal is said in the panel's own words for this reader, in the
// interface language; a kept password is said once, then the card's state is read again (Open works without a
// reload). Escape and Cancel close the window with nothing kept.
//
// "Şu anki parolayı gir" penceresi: tek parola alanı; denenirken pencere kilitli ve adımını söyler. Panel parolayı
// yalnız veritabanı kabul ederse saklar; veritabanı sunucusunda hiçbir şey değişmez.

export const dbmCurrentPasswordURL = (domainId: number, databaseId: number, userId: number) =>
    `/api/v1/domains/${domainId}/databases/${databaseId}/users/${userId}/current-password`;

export interface DBManagerCurrentPasswordProps {
    domainId: number;
    databaseId: number;
    userId: number;
    user: string;
    isAdmin: boolean;
    engine?: string;
    onClose: () => void;
    /** After a kept password: the card reads its state again. */
    onKept: () => void;
    /** For tests: the request. */
    send?: typeof fetch;
}

type Phase =
    | { kind: 'typing' }
    | { kind: 'checking' }
    | { kind: 'refused'; state: DbmState | null }
    | { kind: 'kept' }
    | { kind: 'unknown' };

export function useDbmPasswordWords() {
    const { locale } = useI18n();
    return (key: DbManagerPasswordKey, values?: Record<string, string | number>) => dbManagerPasswordTranslation(locale, key, values);
}

export function DBManagerCurrentPassword({ domainId, databaseId, userId, user, isAdmin, engine, onClose, onKept, send }: DBManagerCurrentPasswordProps) {
    const say = useDbmPasswordWords();
    const [password, setPassword] = useState('');
    const [phase, setPhase] = useState<Phase>({ kind: 'typing' });
    const mounted = useRef(true);
    useEffect(() => () => { mounted.current = false; }, []);
    const checking = phase.kind === 'checking';
    const over = phase.kind === 'kept' || phase.kind === 'unknown';
    const ready = password !== '' && !checking && !over;

    const submit = async (event?: FormEvent<HTMLFormElement>) => {
        event?.preventDefault();
        if (!ready) return;
        const sent = password;
        // The typed password leaves the window's memory when it is sent.
        setPassword('');
        setPhase({ kind: 'checking' });
        let next: Phase;
        try {
            const response = await (send ?? fetch)(dbmCurrentPasswordURL(domainId, databaseId, userId), {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', [REQUEST_ID_HEADER]: newRequestId() },
                body: JSON.stringify({ password: sent }),
            });
            if (response.ok) {
                next = { kind: 'kept' };
            } else {
                let state: DbmState | null = null;
                try {
                    const body = (await response.json()) as Record<string, unknown>;
                    state = decodeDbmState(body?.state);
                } catch {
                    state = null;
                }
                next = { kind: 'refused', state };
            }
        } catch {
            next = { kind: 'unknown' };
        }
        if (!mounted.current) return;
        setPhase(next);
        // A kept password, and an answer that did not arrive: the card reads its state again (reads only).
        if (next.kind === 'kept' || next.kind === 'unknown') onKept();
    };

    const field = `dbm-current-password-${userId}`;
    const reasonID = `${field}-reason`;
    return (
        <Dialog
            id={`dbm-current-password-dialog-${userId}`}
            icon={KeyRound}
            width="md"
            title={say('dbmpw.title')}
            description={say('dbmpw.intro', { user })}
            busy={checking}
            onDismiss={onClose}
            onSubmit={(event) => void submit(event)}
            noValidate
            actions={over ? (
                <Button variant="primary" onClick={onClose} data-dbmpw-close="">{say('dbmpw.close')}</Button>
            ) : (
                <>
                    <Button onClick={onClose} disabled={checking} data-dbmpw-cancel="">{say('dbmpw.cancel')}</Button>
                    <Button type="submit" variant="primary" disabled={!ready} loading={checking}
                        aria-describedby={password === '' && !checking ? reasonID : undefined} data-dbmpw-check="">
                        {say('dbmpw.check')}
                    </Button>
                </>
            )}
        >
            <div className="space-y-3" data-dbmpw-phase={phase.kind}>
                {!over && (
                    <label className="block" htmlFor={field}>
                        <span className="mb-1 block text-xs text-fg-muted">{say('dbmpw.field')}</span>
                        {/* Not the panel sign-in's password: the browser must not fill it with the panel's saved one
                            (A-M2). "new-password" is what browsers honour for that on a password field; "off" is
                            largely ignored there. A browser may still offer to save what was typed. */}
                        <PasswordInput id={field} value={password} onChange={setPassword} autoComplete="new-password" autoFocus
                            maxLength={1024} disabled={checking} data-dbmpw-input="" />
                    </label>
                )}
                {password === '' && !checking && !over && (
                    <p id={reasonID} className="text-xs text-fg-muted" data-dbmpw-reason="">{say('dbmpw.typeFirst')}</p>
                )}
                {checking && (
                    <ol className="space-y-1 text-sm" data-dbmpw-steps="">
                        <li data-dbmpw-step="check"><Checking label={say('dbmpw.stepCheck')} /></li>
                        <li className="pl-6 text-fg-muted" data-dbmpw-step="keep">{say('dbmpw.stepKeep')}</li>
                    </ol>
                )}
                {phase.kind === 'refused' && (phase.state
                    ? <DbmStateLine state={phase.state} isAdmin={isAdmin} engine={engine} />
                    : <p className="rounded-lg border border-border bg-surface-2/50 px-3 py-2 text-sm text-fg" data-dbmpw-said="refused">{say('dbmpw.refused')}</p>)}
                {phase.kind === 'kept' && (
                    <p className="flex items-start gap-2 rounded-lg border border-success/30 bg-success/10 px-3 py-2 text-sm text-fg" data-dbmpw-said="kept" role="status">
                        <Check className="mt-0.5 h-4 w-4 shrink-0 text-success" aria-hidden="true" />
                        <span>{say('dbmpw.kept')}</span>
                    </p>
                )}
                {phase.kind === 'unknown' && (
                    <p className="rounded-lg border border-border bg-surface-2/50 px-3 py-2 text-sm text-fg" data-dbmpw-said="unknown" role="status">{say('dbmpw.unknown')}</p>
                )}
            </div>
        </Dialog>
    );
}
