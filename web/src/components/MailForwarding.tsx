import { useState } from 'react';
import { Check } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { readApiError, type ApiError } from '../lib/apiError';
import { invalidate } from '../lib/remote';
import { Button, ErrorBanner, inputClass } from './ui';
import {
    forwardDestinations, forwardingOf, forwardProblem, forwardRefusalKeys, maxForwardDestinations, splitForwardDestinations,
    type ForwardSay, type ForwardStart, type Forwarding,
} from '../lib/mailForward';

// The one forwarding form (20 December 2026), loaded with its own chunk: a new
// forwarder, a change of one, a mailbox's "Forward…" and "Add an alias" all
// open it. Several addresses, typed or pasted; for a mailbox "Keep it in the
// mailbox too", on unless the forwarder already sends its mail only elsewhere.
// What happens to the mail is said in a sentence before Save; nothing is saved
// without Save.
//
// Tek yönlendirme formu: yeni yönlendirme, değiştirme, posta kutusunun
// "Yönlendir…" ve "Takma ad ekle" eylemleri hep bunu açar. Kaydet'ten önce
// postaya ne olacağı bir cümleyle söylenir.

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

export default function MailForwardingForm({ domainId, domainName, start, forwardings, mailboxes, onClose }: {
    domainId: number;
    domainName: string;
    start: ForwardStart;
    /** The domain's forwarders as last read. */
    forwardings: Forwarding[];
    /** The domain's mailbox addresses, or null while they are not known. */
    mailboxes: string[] | null;
    onClose: () => void;
}) {
    const { t } = useI18n();
    const [id, setId] = useState<number | undefined>(start.id);
    const [lockedSource, setLockedSource] = useState(start.source ?? '');
    const [typedSource, setTypedSource] = useState('');
    const [text, setText] = useState(start.destinations.join('\n'));
    const [keep, setKeep] = useState(start.keep ?? true);
    const [version, setVersion] = useState(start.version ?? '');
    const [saving, setSaving] = useState(false);
    const [refusal, setRefusal] = useState<ApiError | null>(null);

    const typed = typedSource.trim().toLowerCase();
    const source = lockedSource !== '' ? lockedSource.toLowerCase() : typed === '' ? '' : typed.includes('@') ? typed : `${typed}@${domainName}`;
    const listed = forwardingOf(forwardings, source);
    const isMailbox = source !== '' && (mailboxes !== null ? mailboxes.some((address) => same(address, source)) : listed?.source_is_mailbox === true);
    const items = splitForwardDestinations(text);
    // A second forwarder for an address that has one is not made: that one is changed.
    const existing = id === undefined && listed ? listed : undefined;
    const problem: ForwardSay | null = source === '' ? { key: 'mfwd.problem.source', vars: { domain: domainName } }
        : existing ? { key: 'mfwd.problem.exists', vars: { address: existing.source } }
        : forwardProblem(source, items, isMailbox);
    const list = items.join(', ');
    const says: ForwardSay | null = problem ? null
        : isMailbox && keep ? { key: 'mfwd.says.keep', vars: { source, list } }
        : isMailbox ? { key: 'mfwd.says.only', vars: { source, list } }
        : { key: 'mfwd.says.plain', vars: { source, list } };

    const edited = () => setRefusal(null);
    const changeThat = (forwarding: Forwarding) => {
        // The addresses typed here join the ones it has; nothing is saved yet.
        const merged = [...forwardDestinations(forwarding)];
        for (const item of items) if (!merged.some((address) => same(address, item)) && !same(item, forwarding.source)) merged.push(item);
        setId(forwarding.id);
        setLockedSource(forwarding.source);
        setText(merged.join('\n'));
        setKeep(forwarding.keep_in_mailbox === true);
        setVersion(forwarding.version ?? '');
        setRefusal(null);
    };
    // After a change refused as built from an earlier state: the form shows
    // what is saved now, with its version; nothing is saved until Save.
    const stale = refusal?.code === 'SETTINGS_CHANGED' || refusal?.code === 'SETTINGS_VERSION_REQUIRED';
    const current = stale && id !== undefined ? forwardings.find((forwarding) => forwarding.id === id) : undefined;
    const showSaved = (forwarding: Forwarding) => {
        setText(forwardDestinations(forwarding).join('\n'));
        setKeep(forwarding.keep_in_mailbox === true);
        setVersion(forwarding.version ?? '');
        setRefusal(null);
    };

    const save = async () => {
        if (problem || saving) return;
        setSaving(true);
        setRefusal(null);
        // "Keep" is sent only for a mailbox; for any other address the Panel refuses it.
        const keepPart = isMailbox ? { keep_in_mailbox: keep } : {};
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/forwardings`, {
                method: id === undefined ? 'POST' : 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(id === undefined ? { source, destinations: items, ...keepPart } : { id, version, destinations: items, ...keepPart }),
            });
            if (!res.ok) {
                const answer = await readApiError(res);
                // The list may be behind (deleted or made meanwhile): it is read again.
                if (answer.code === 'MAIL_FORWARD_NOT_FOUND' || answer.code === 'MAIL_FORWARD_EXISTS'
                    || answer.code === 'SETTINGS_CHANGED' || answer.code === 'SETTINGS_VERSION_REQUIRED') invalidate('mail');
                setRefusal(answer);
                return;
            }
            showToast('success', t(id === undefined ? 'mail.forwarderCreated' : 'mfwd.saved'));
            invalidate('mail');
            onClose();
        } catch {
            // No answer: whether it was saved is not known; the list is read again.
            showToast('error', t('common.resultUnknown'));
            invalidate('mail');
        } finally {
            setSaving(false);
        }
    };

    const refusalKey = refusal?.code ? forwardRefusalKeys[refusal.code] : undefined;
    const refusedExisting = refusal?.code === 'MAIL_FORWARD_EXISTS' ? forwardingOf(forwardings, source) : undefined;
    const problemShown = refusal ? null : problem;
    const changeTarget = refusal ? refusedExisting : existing;

    return (
        <section className="mb-4 rounded-lg border border-border bg-surface-2/50 p-4" data-mail-forward-form={id ?? 'new'}>
            <h3 className="mb-3 text-sm font-semibold text-fg">
                {lockedSource !== '' ? t('mfwd.editTitle', { source: lockedSource }) : t('mfwd.newTitle')}
            </h3>
            <div className="grid grid-cols-1 gap-3">
                {lockedSource === '' && (
                    <label>
                        <span className="mb-1 block text-xs text-fg-muted">{t('mfwd.source')}</span>
                        <div className="field-lg flex items-center rounded-lg border border-border bg-surface focus-within:border-primary focus-within:ring-2 focus-within:ring-primary/30">
                            <input value={typedSource} onChange={(e) => { setTypedSource(e.target.value); edited(); }} placeholder="info" disabled={saving}
                                className="field-full min-w-0 flex-1 bg-transparent px-3 py-2 text-sm text-fg outline-none" />
                            {!typedSource.includes('@') && <span className="whitespace-nowrap px-2 text-sm text-fg-subtle">@{domainName}</span>}
                        </div>
                    </label>
                )}
                <label>
                    <span className="mb-1 block text-xs text-fg-muted">{t('mfwd.destinations')}</span>
                    <textarea value={text} onChange={(e) => { setText(e.target.value); edited(); }} rows={Math.min(Math.max(items.length + 1, 3), 8)}
                        spellCheck={false} disabled={saving} placeholder={'someone@example.test\nanother@example.test'} aria-describedby="mail-forward-hint"
                        className={`${inputClass} field-lg`} />
                    <span id="mail-forward-hint" className="mt-1 block text-xs text-fg-muted">{t('mfwd.destinationsHint')}</span>
                    {items.length === maxForwardDestinations && <span className="mt-1 block text-xs text-fg-muted" data-forward-at-max="">{t('mfwd.atMax', { max: maxForwardDestinations })}</span>}
                </label>
                {isMailbox && (
                    <label className="flex items-start gap-2 text-sm text-fg">
                        <input type="checkbox" className="mt-0.5 h-4 w-4" checked={keep} disabled={saving} onChange={(e) => { setKeep(e.target.checked); edited(); }} data-forward-keep="" />
                        <span>{t('mfwd.keep')}</span>
                    </label>
                )}
            </div>
            {/* What happens to the mail, before Save; a mailbox that will no longer receive mail is said as a warning. */}
            {says && (
                <p className={`mt-3 rounded-lg px-3 py-2 text-sm ${says.key === 'mfwd.says.only' ? 'border border-warning-mark/50 bg-warning-mark/20 text-fg' : 'border border-border text-fg-muted'}`}
                    data-forward-says={says.key}>
                    {t(says.key, says.vars)}
                </p>
            )}
            {refusal && (refusalKey ? (
                <p role="alert" className="mt-3 rounded-lg border border-danger/30 bg-danger/10 px-3 py-2 text-sm text-danger" data-forward-refused={refusal.code}>
                    {t(refusalKey, { address: refusal.vars?.address ?? source, count: refusal.vars?.count ?? items.length, max: refusal.vars?.max ?? maxForwardDestinations })}
                </p>
            ) : (
                <ErrorBanner className="mt-3" error={refusal} sentence={id === undefined ? 'mail.forwarderFailed' : 'mfwd.failed'} />
            ))}
            <div className="mt-3 flex flex-wrap items-center justify-end gap-2">
                {problemShown && <p id="mail-forward-reason" className="mr-auto text-sm text-fg" data-blocked-reason="">{t(problemShown.key, problemShown.vars)}</p>}
                {current && current.version !== version && (
                    <Button type="button" onClick={() => showSaved(current)} disabled={saving}>{t('mfwd.reread')}</Button>
                )}
                {changeTarget && (
                    <Button type="button" onClick={() => changeThat(changeTarget)} disabled={saving}>{t('mfwd.changeExisting')}</Button>
                )}
                <Button type="button" variant="secondary" onClick={onClose} disabled={saving}>{t('mail.cancel')}</Button>
                <Button type="button" variant="primary" icon={Check} loading={saving} disabled={problem !== null || saving}
                    aria-describedby={problemShown ? 'mail-forward-reason' : undefined} onClick={() => void save()}>
                    {saving ? t('mfwd.saving') : t('mfwd.save')}
                </Button>
            </div>
        </section>
    );
}
