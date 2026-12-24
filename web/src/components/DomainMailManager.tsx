import { Fragment, lazy, Suspense, useCallback, useState, useEffect, useRef } from 'react';
import { Mail, Plus, Trash2, ArrowRight, AtSign, Pencil, Info, KeyRound, CalendarClock, Eraser, LifeBuoy, ExternalLink, Send, Server, Copy } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { formatDate, formatTime } from '../lib/dateFormat';
import { sizeWord } from './kit/words';
import { readApiError, type ApiError } from '../lib/apiError';
import { useRefusal } from '../lib/useRefusal';
import type { TranslationKey } from '../i18n/en';
import { invalidate, lastKnown, useRemote, useRereadWhileRechecking, type Remote } from '../lib/remote';
import { Button, Checking, CouldNotCheck, Dialog, ErrorBanner, KnownEmpty, RemoteGate, UsageBar, inputClass } from './ui';
import { MailAuthPanel } from './MailAuthPanel';
import { MailSendingAddresses, type MailHostRecord, type SendingAddress, type SPFMissesIPv6 } from './MailSendingAddresses';
import { MailSettingsPanel, rblSentence } from './MailSettingsPanel';
import { MailAutoresponderDialog } from './MailAutoresponderDialog';
import { confirmAction } from '../lib/confirmAction';
import { flowSteps, sendWithSteps } from '../lib/requestProgress';
import { runBulk, type BulkOutcome, type BulkTarget } from '../lib/bulkMailbox';
import { PasswordInput } from './PasswordInput';
import { passwordAcceptable } from '../lib/passwordPolicy';
import { useAuth } from '../auth/AuthContext';
import { RowActions, type RowAction } from './kit/rows/RowActions';
import { decodeMailSetup, mailSetupURL, webmailSignInURL } from '../lib/mailSetup';
import { decodeDomainOutgoing, domainOutgoingURL, limitsApplied } from '../lib/mailOutgoing';
import { forwardDestinations, forwardingOf, forwardRowSay, forwardStartOf, mailboxForwardSay, type ForwardStart, type Forwarding } from '../lib/mailForward';
import { MailboxSizeField } from './MailboxSizeField';
import { MAILBOX_DEFAULT_MB, MAILBOX_NO_LIMIT, draftToMb, mailboxSizeText, sizeDraft, type MailboxSizeDraft } from '../lib/mailboxSize';

interface EmailAccount {
    id: number;
    address: string;
    quota_mb: number;
}

interface QuotaUsage {
    email: string;
    used_kb: number;
    limit_kb: number;
    available: boolean;
}

interface QuotaStatus {
    plugin_enabled: boolean;
    usages: QuotaUsage[];
}

interface DomainMailManagerProps {
    domainId: number;
    domainName: string;
    readOnly?: boolean;
    /** A team member without the backups permission does not get the Mail backups tab. */
    showBackups?: boolean;
    /** The job of "Bring mail back" the address names, and where a new one is written. */
    backJob?: string;
    onBackJob?: (job: string) => void;
}

// The decoders of the three reads of this screen. An answer that does not hold
// its list is not the contract and is unknown; it is never an empty list.
// Bu ekranın üç okumasının çözücüleri. Listesini taşımayan yanıt bilinmeyendir;
// asla boş liste değildir.
function decodeAccounts(raw: unknown): EmailAccount[] {
    const accounts = (raw as { accounts?: unknown } | null)?.accounts;
    if (!Array.isArray(accounts)) throw new Error('accounts');
    return accounts as EmailAccount[];
}
function decodeForwardings(raw: unknown): Forwarding[] {
    const forwardings = (raw as { forwardings?: unknown } | null)?.forwardings;
    if (!Array.isArray(forwardings)) throw new Error('forwardings');
    return forwardings as Forwarding[];
}
function decodeQuota(raw: unknown): QuotaStatus {
    const status = raw as Partial<QuotaStatus> | null;
    if (!status || typeof status.plugin_enabled !== 'boolean') throw new Error('quota');
    return { plugin_enabled: status.plugin_enabled, usages: Array.isArray(status.usages) ? status.usages : [] };
}

// The number beside a tab: the count once the list is known, "…" while it is
// read and "–" when it could not be read. Never a zero nobody counted.
// Sekmenin yanındaki sayı: liste bilinince sayı, okunurken "…", okunamayınca "–".
const countOf = (remote: Remote<unknown[]>) => (remote.state === 'known' ? remote.value.length : remote.state === 'loading' ? '…' : '–');
const WebmailAccess = lazy(() => import('./WebmailAccess'));
// alpha.128: each mailbox's hourly sending limit and a security pause; since
// alpha.135 a line on each row, one problem line and the limit's dialog (own chunk).
const OutgoingNotice = lazy(() => import('./OutgoingMailboxLimits').then((module) => ({ default: module.OutgoingNotice })));
const OutgoingRowLine = lazy(() => import('./OutgoingMailboxLimits').then((module) => ({ default: module.OutgoingRowLine })));
const OutgoingPausedRow = lazy(() => import('./OutgoingMailboxLimits').then((module) => ({ default: module.OutgoingPausedRow })));
const OutgoingLimitDialog = lazy(() => import('./OutgoingMailboxLimits').then((module) => ({ default: module.OutgoingLimitDialog })));
// alpha.128 (G9): "did a message arrive?" for this domain (own chunk).
const MailDeliveryLookup = lazy(() => import('./MailDeliveryLookup'));
// 20 Dec 2026: copying mail from another server (its own chunk, with its copy).
const MailCopySection = lazy(() => import('./MailCopy'));
const MailCopyOpen = lazy(() => import('./MailCopy').then((module) => ({ default: module.MailCopyOpen })));
const MailCopyHint = lazy(() => import('./MailCopy').then((module) => ({ default: module.MailCopyHint })));
// alpha.128 (G25): send only, and the reply unknown addresses get (own chunk).
const DomainMailOptions = lazy(() => import('./DomainMailOptions'));
// 23 Dec 2026: the nightly copies of the mailboxes (own chunk, with its copy).
const DomainMailBackups = lazy(() => import('./DomainMailBackups'));
const MailBack = lazy(() => import('./MailBack'));
const MailRemote = lazy(() => import('./MailRemote'));
// alpha.130: a mailbox's recovery address (own chunk).
const MailboxRecoveryDialog = lazy(() => import('./MailboxRecoveryDialog'));
// alpha.138: one mailbox's connection settings, from the Settings tab's own read (own chunk).
const MailboxConnectionDialog = lazy(() => import('./MailboxConnectionDialog'));
// 20 Dec 2026: the one forwarding form, to several addresses and, for a
// mailbox, keeping the mail there too (own chunk).
const MailForwardingForm = lazy(() => import('./MailForwarding'));

export function DomainMailManager({ domainId, domainName, readOnly = false, showBackups = true, backJob = '', onBackJob }: DomainMailManagerProps) {
    const { t, locale } = useI18n();
    const { role } = useAuth();
    const [activeTab, setActiveTab] = useState<'accounts' | 'forwarding' | 'auth' | 'settings' | 'backups'>('accounts');
    // "Bring mail back" is a page of its own: it stands in the place of the tabs.
    const [backFor, setBackFor] = useState<Array<{ id: number; address: string }> | null>(null);
    // Opened by the address: its job is shown again after a reload.
    const [backAgain, setBackAgain] = useState(false);
    // So is "Remote copy" ('on': with its switch on already, nothing saved).
    const [remote, setRemote] = useState<'' | 'open' | 'on'>('');
    useEffect(() => { setBackFor(null); setBackAgain(backJob !== ''); setRemote(''); }, [domainId]);
    // The two lists are read once for the screen, so the number beside each
    // tab is the server's and not a zero for a tab nobody opened yet. Each is
    // being read, could not be read, or known (9 Oct 2026): a failed read used
    // to leave an empty list with no message.
    // İki liste ekran için bir kez okunur. Her biri okunuyor, okunamadı ya da
    // biliniyor durumundadır.
    const accountsRead = useRemote(`/api/v1/domains/${domainId}/mail/accounts`, decodeAccounts);
    const forwardingsRead = useRemote(`/api/v1/domains/${domainId}/mail/forwardings`, decodeForwardings);
    const [showForm, setShowForm] = useState(false);

    const [user, setUser] = useState('');
    const [pass, setPass] = useState('');
    // The new mailbox's largest size, typed in GB (20 Dec 2026); 1 GB as before.
    const [quota, setQuota] = useState<MailboxSizeDraft>(() => sizeDraft(MAILBOX_DEFAULT_MB));
    const [forwardStart, setForwardStart] = useState<ForwardStart>({ destinations: [] });

    // Live quota usage arrives separately from the (fast) account list; the
    // doveadm calls behind it can be slow with many mailboxes.
    // Canlı kota kullanımı (hızlı) hesap listesinden ayrı gelir; arkasındaki
    // doveadm çağrıları çok kutuda yavaş olabilir.
    const quotaRead = useRemote(activeTab === 'accounts' ? `/api/v1/domains/${domainId}/mail/quota` : null, decodeQuota);
    const quotaStatus = quotaRead.remote.state === 'known' ? quotaRead.remote.value : null;
    const [editingQuota, setEditingQuota] = useState<number | null>(null);
    const [quotaDraft, setQuotaDraft] = useState<MailboxSizeDraft>(() => sizeDraft(MAILBOX_DEFAULT_MB));
    // A mailbox row's "Copy its mail…": the copy window opens for that one mailbox.
    const [copyFor, setCopyFor] = useState<{ accountId: number; at: number } | null>(null);
    const clearCopyFor = useCallback(() => setCopyFor(null), []);
    const [passwordAccount, setPasswordAccount] = useState<EmailAccount | null>(null);
    const [autoreplyAccount, setAutoreplyAccount] = useState<EmailAccount | null>(null);
    const [recoveryAccount, setRecoveryAccount] = useState<EmailAccount | null>(null);
    const [limitAccount, setLimitAccount] = useState<EmailAccount | null>(null);
    // alpha.138: the address whose connection settings window is open. Seeing
    // the row is enough: the window only reads, nothing secret is in it.
    // Bağlantı bilgileri penceresi açık olan adres; satırı gören açabilir.
    const [connectionFor, setConnectionFor] = useState<string | null>(null);
    useEffect(() => setConnectionFor(null), [domainId]);
    // alpha.135: each row opens webmail with its own address filled in, when
    // webmail works (otherwise the card above the list says why and the row
    // has no such action); the limit's action exists only while the sending
    // limits are really applied on this server.
    // Her satır web postasını kendi adresiyle açar; sınır eylemi yalnız
    // gönderim sınırları gerçekten uygulanırken vardır.
    const setupRead = useRemote(activeTab === 'accounts' ? mailSetupURL(domainId) : null, decodeMailSetup);
    const webmail = setupRead.remote.state === 'known' ? setupRead.remote.value.webmail : null;
    const outgoingRead = useRemote(activeTab === 'accounts' ? domainOutgoingURL(domainId) : null, decodeDomainOutgoing);
    const limitsOn = limitsApplied(lastKnown(outgoingRead.remote)?.value);
    const [newPassword, setNewPassword] = useState('');
    const [passwordConfirmation, setPasswordConfirmation] = useState('');
    const [passwordSaving, setPasswordSaving] = useState(false);
    const passwordRequestRef = useRef<AbortController | null>(null);
    useEffect(() => {
        setShowForm(false);
        setEditingQuota(null);
    }, [domainId, activeTab, readOnly]);
    // 21 Dec 2026 (seen in the beta.5 check): the form kept "No limit" from
    // the mailbox created before, so the next mailbox was made without a
    // limit by accident. Every time the form closes (created, cancelled,
    // another tab or domain) the size goes back to the default; a size is
    // never carried from one mailbox to the next.
    useEffect(() => {
        if (!showForm) setQuota(sizeDraft(MAILBOX_DEFAULT_MB));
    }, [showForm]);
    // alpha.128 (G20): "Add an alias" under a mailbox opens the forwarding
    // form with the mailbox as the destination; since 20 Dec 2026 a mailbox's
    // "Forward…" opens the same form with the mailbox as the forwarded address.
    const [forwardFor, setForwardFor] = useState<ForwardStart | null>(null);
    useEffect(() => {
        if (activeTab === 'forwarding' && forwardFor) {
            setShowForm(true);
            setForwardStart(forwardFor);
            setForwardFor(null);
        }
    }, [activeTab, forwardFor]);
    const knownForwardings = forwardingsRead.remote.state === 'known' ? forwardingsRead.remote.value : [];
    const openForward = (address: string) => {
        const forwarding = forwardingOf(knownForwardings, address);
        setForwardFor(forwarding ? forwardStartOf(forwarding) : { source: address, destinations: [] });
        setActiveTab('forwarding');
    };
    // What a mailbox deletion keeps: the forwarding of its address goes on.
    const forwardStays = (address: string) => {
        const forwarding = forwardingOf(knownForwardings, address);
        const list = forwarding ? forwardDestinations(forwarding) : [];
        return list.length > 0 ? [t('mail.delete.forwardStays', { address, list: list.join(', ') })] : [];
    };

    useEffect(() => {
        // A mailbox secret must not survive an authorization or domain context
        // change, even briefly in an otherwise hidden dialog.
        passwordRequestRef.current?.abort();
        passwordRequestRef.current = null;
        setPasswordAccount(null);
        setNewPassword('');
        setPasswordConfirmation('');
        setPasswordSaving(false);

        return () => {
            passwordRequestRef.current?.abort();
            passwordRequestRef.current = null;
        };
    }, [domainId, readOnly, activeTab]);

    // After a change of this screen the list it changed is read again, and
    // with the mailboxes their usage.
    // Bu ekranın bir değişikliğinden sonra değiştirdiği liste yeniden okunur.
    // The change is named, not the list: the mailboxes, the forwarders, the
    // usage, the dashboard's counter and the plan's usage all read again
    // wherever they are shown (owner rule 2026-10-31).
    // Değişiklik adlandırılır: posta kutuları, yönlendirmeler, kullanım, pano
    // sayacı ve paket kullanımı nerede gösteriliyorsa yeniden okunur.
    const reloadAccounts = () => { invalidate('mail'); };
    const reloadForwardings = () => { invalidate('mail'); };

    // A refused change stays above the list with its fix until the next one
    // succeeds (owner feedback 2026-10-31), said once: the banner, not also a
    // toast (owner, 6 Nov 2026: the weak-password refusal was shown twice).
    const { refusal, setRefusal } = useRefusal();
    const refuse = (problem: ApiError, sentence: TranslationKey) => {
        // Said once, in the banner (useRefusal): no notice repeats it.
        setRefusal({ problem, sentence });
    };
    // The change-password dialogue's own refusal, shown inside it.
    const [passwordRefusal, setPasswordRefusal] = useState<ApiError | null>(null);
    // A failure keeps the reason the server gave; a lost answer says nothing more.
    const failedCreate = (failure: unknown, sentence: TranslationKey) => {
        if (failure instanceof Error && failure.constructor === Error) { refuse({ message: failure.message.trim() }, sentence); return; }
        // No readable answer: whether it was made is not known; the list is read again.
        showToast('error', t('common.resultUnknown'));
        reloadAccounts();
        reloadForwardings();
    };
    // What still keeps Create off, in the form's own words (owner feedback 2026-10-31).
    const createMissing = [...(!user.trim() ? [t('mail.username')] : []), ...(!pass ? [t('mail.password')] : []), ...(draftToMb(quota) === null ? [t('mail.quota')] : [])];

    // A typed password that breaks the rule keeps Create off; the field itself
    // names what is still needed.
    const createPasswordWeak = activeTab === 'accounts' && pass !== '' && !passwordAcceptable(pass, 'mailbox');

    const createAccount = async () => {
        const quotaMb = draftToMb(quota);
        if (readOnly || !user || !pass || !passwordAcceptable(pass, 'mailbox') || quotaMb === null) return;
        const address = `${user}@${domainName}`;
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/accounts`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ address, password: pass, quota_mb: quotaMb }),
            });
            // A coded refusal (the mailbox already exists, a plan limit) keeps
            // its own words and stays above the list with its fix.
            if (!res.ok) { refuse(await readApiError(res), 'mail.createFailed'); return; }
            const data = await res.json();
            if (!data.success) throw new Error(typeof data.error === 'string' ? data.error : '');
            // alpha.135: mail an earlier deletion had left at this address was
            // put aside first; only the administrator is told, in one line.
            const left = data.left_held as { bytes?: number; remove_after?: string } | undefined;
            // alpha.138: the result offers the new mailbox's connection settings,
            // the ones its maker usually hands on (one key per mailbox).
            showToast('success', left && typeof left.remove_after === 'string'
                ? `${t('mail.accountCreated')} ${t('mail.leftHeld', { size: sizeWord(Math.max(left.bytes ?? 0, 0), locale), date: formatDate(left.remove_after, locale) })}`
                : t('mail.accountCreated'),
            { key: `mail-created:${address}`, action: { label: t('mail.row.connectionShow'), run: () => setConnectionFor(address) } });
            setRefusal(null);
            setShowForm(false);
            setUser('');
            setPass('');
            reloadAccounts();
        } catch (failure) {
            // The server's reason (taken, quota, plan limit) stays with the sentence, on the page too.
            failedCreate(failure, 'mail.createFailed');
        }
    };

    // alpha.144 (alpha.143 lab; review of PR #355, finding 3): the
    // administrator adopts an empty mailbox the server holds without a row;
    // its password is replaced by the one typed in the window (the shared
    // password window below), so no earlier password survives.
    const [adoptAddress, setAdoptAddress] = useState<string | null>(null);
    const openAdopt = (address: string) => {
        if (readOnly || !address) return;
        setNewPassword('');
        setPasswordConfirmation('');
        setPasswordRefusal(null);
        setAdoptAddress(address);
    };

    const saveQuota = async (id: number) => {
        const quotaMb = draftToMb(quotaDraft);
        if (readOnly || quotaMb === null) return;
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/accounts`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ id, quota_mb: quotaMb }),
            });
            if (!res.ok) { refuse(await readApiError(res), 'mail.quotaFailed'); return; }
            setRefusal(null);
            showToast('success', t('mail.quotaUpdated'));
            setEditingQuota(null);
            reloadAccounts();
        } catch {
            // No answer: whether it changed is not known; the list is read again.
            showToast('error', t('common.resultUnknown'));
            reloadAccounts();
            reloadForwardings();
        }
    };

    const deleteAccount = async (id: number, address: string) => {
        if (readOnly) return;
        // alpha.135: its messages are kept 30 days (Maintenance → What
        // deletions left), then deleted; a mailbox made again starts empty.
        await confirmAction({ message: t('mail.confirmDeleteAccount', { name: address }), confirmLabel: t('common.delete'), tone: 'danger',
            kept: [t('holding.mailboxKept'), ...forwardStays(address)],
            action: async () => {
                try {
                    const res = await fetch(`/api/v1/domains/${domainId}/mail/accounts?id=${id}`, { method: 'DELETE' });
                    if (!res.ok) { refuse(await readApiError(res), 'mail.deleteAccountFailed'); return; }
                    setRefusal(null);
                    const answer = await res.json().then((value: unknown) => value as { held?: { bytes?: number; remove_after?: string } } | null, () => null);
                    const held = answer?.held && typeof answer.held.remove_after === 'string' ? answer.held : null;
                    showToast('success', held
                        ? [t('holding.mailboxKeptUntil', { name: address, size: sizeWord(Math.max(held.bytes ?? 0, 0), locale), date: formatDate(held.remove_after as string, locale) }),
                            ...(role === 'admin' ? [] : [t('holding.mailboxAskProvider')])].join(' ')
                        : t('mail.accountDeleted'));
                    reloadAccounts();
                } catch {
                    // No answer: whether it changed is not known; the list is read again.
                    showToast('error', t('common.resultUnknown'));
                    reloadAccounts();
                    reloadForwardings();
                }
            },
        });
    };

    // alpha.128 (G20): several mailboxes at once. One confirmation, one real
    // server call and one step per mailbox; the list is read again after.
    const [selected, setSelected] = useState<Set<number>>(() => new Set());
    const [bulkMode, setBulkMode] = useState<'default' | 'custom' | 'unlimited'>('default');
    const [bulkPerHour, setBulkPerHour] = useState(100);
    const [bulkLimitOpen, setBulkLimitOpen] = useState(false);
    useEffect(() => { setSelected(new Set()); setBulkLimitOpen(false); }, [domainId, activeTab]);
    const toggleSelected = (id: number) => setSelected((current) => {
        const next = new Set(current);
        if (next.has(id)) next.delete(id); else next.add(id);
        return next;
    });
    const outcomeOf = async (res: Response): Promise<BulkOutcome> => {
        if (res.ok) return { ok: true };
        return { ok: false, reason: (await readApiError(res)).message || t('common.error') };
    };
    const runBulkAction = async (accounts: EmailAccount[], title: string, message: string, label: TranslationKey, tone: 'default' | 'danger',
        call: (account: EmailAccount) => Promise<Response>, outcome?: (res: Response) => Promise<BulkOutcome>) => {
        const targets: BulkTarget[] = accounts.filter((a) => selected.has(a.id)).map((a) => ({ id: a.id, label: a.address }));
        if (readOnly || targets.length === 0) return;
        await confirmAction({
            title, message, tone, confirmLabel: title, progressTitle: title,
            action: async (report) => {
                const byID = new Map(accounts.map((a) => [a.id, a]));
                const result = await runBulk(targets, async (target) => (outcome ?? outcomeOf)(await call(byID.get(target.id)!)),
                    (steps) => report.steps(steps),
                    { stepLabel: (target) => t(label, { name: target.label }), unknownNote: t('common.resultUnknown'), notStartedNote: t('mail.bulk.notStarted') });
                invalidate('mail');
                setSelected(new Set());
                if (result.unknown !== null) return { state: 'unknown', reason: t('common.resultUnknown') };
                if (result.refused.length > 0) return { state: 'failed', reason: t('mail.bulk.someRefused', { done: result.done.length, refused: result.refused.length }) };
                return { state: 'done', message: t('mail.bulk.done', { n: result.done.length }) };
            },
        });
    };
    // A saved limit the server did not take at once says so on its step
    // (alpha.128 lab: no silent deferral): pending is the worker's next
    // round, off means the outgoing limits are not turned on.
    const limitOutcomeOf = async (res: Response): Promise<BulkOutcome> => {
        if (!res.ok) return outcomeOf(res);
        let answer: { applied?: boolean; unknown?: boolean; pending?: boolean; off?: boolean; code?: string } = {};
        try { answer = await res.json(); } catch { return { ok: true, note: t('mail.bulk.limitUnknown') }; }
        if (answer.code) return { ok: false, reason: t('mail.bulk.limitRefused') };
        if (answer.unknown) return { ok: true, note: t('mail.bulk.limitUnknown') };
        if (answer.off) return { ok: true, note: t('mail.bulk.limitOff') };
        if (answer.pending || answer.applied === false) return { ok: true, note: t('mail.bulk.limitPending') };
        return { ok: true };
    };
    const bulkLimit = async (accounts: EmailAccount[]) => runBulkAction(accounts, t('mail.bulk.limitTitle', { n: selected.size }),
        t('mail.bulk.limitConfirm', { n: selected.size }), 'mail.bulk.limitStep', 'default',
        (account) => fetch(`/api/v1/domains/${domainId}/mail/outgoing`, {
            method: 'PUT', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ id: account.id, mode: bulkMode, per_hour: bulkMode === 'custom' ? bulkPerHour : 0 }),
        }), limitOutcomeOf);
    const bulkEmpty = async (accounts: EmailAccount[]) => runBulkAction(accounts, t('mail.bulk.emptyTitle', { n: selected.size }),
        t('mail.bulk.emptyConfirm', { n: selected.size }), 'mail.bulk.emptyStep', 'danger',
        (account) => fetch(`/api/v1/domains/${domainId}/mail/accounts/empty`, {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id: account.id }),
        }));
    const bulkDelete = async (accounts: EmailAccount[]) => runBulkAction(accounts, t('mail.bulk.deleteTitle', { n: selected.size }),
        [t('mail.bulk.deleteConfirm', { n: selected.size }), t('holding.mailboxKept'),
            ...(accounts.some((a) => selected.has(a.id) && forwardStays(a.address).length > 0) ? [t('mail.delete.forwardsStay')] : [])].join(' '),
        'mail.bulk.deleteStep', 'danger',
        (account) => fetch(`/api/v1/domains/${domainId}/mail/accounts?id=${account.id}`, { method: 'DELETE' }));

    // alpha.128 (G20): every message of one mailbox removed by Dovecot; the
    // mailbox, its password and settings stay. Asked first, then the server's steps.
    const emptyAccount = async (account: EmailAccount) => {
        if (readOnly) return;
        await confirmAction({
            title: t('mail.empty.title', { name: account.address }),
            message: t('mail.empty.confirm', { name: account.address }),
            confirmLabel: t('mail.empty.confirmLabel'),
            tone: 'danger',
            progressTitle: t('mail.empty.progress', { name: account.address }),
            action: async (report) => {
                try {
                    const res = await sendWithSteps(report, flowSteps(t, 'mailEmpty', ['check!', 'empty'], { name: account.address }), t, `mailEmpty.${account.id}`,
                        (headers) => fetch(`/api/v1/domains/${domainId}/mail/accounts/empty`, {
                            method: 'POST',
                            headers: { ...headers, 'Content-Type': 'application/json' },
                            body: JSON.stringify({ id: account.id }),
                        }));
                    if (!res.ok) return { state: 'failed', reason: (await readApiError(res)).message || t('common.error') };
                    const answer = await res.json() as { messages?: number };
                    return { state: 'done', message: (answer.messages ?? -1) >= 0 ? t('mail.empty.doneCount', { n: answer.messages ?? 0 }) : t('mail.empty.done') };
                } catch {
                    return { state: 'unknown', reason: t('common.resultUnknown') };
                } finally {
                    invalidate('mail');
                }
            },
        });
    };

    const openPasswordDialog = (account: EmailAccount) => {
        if (readOnly) return;
        setPasswordAccount(account);
        setNewPassword('');
        setPasswordConfirmation('');
        setPasswordRefusal(null);
    };

    const closePasswordDialog = () => {
        if (passwordSaving) return;
        setPasswordAccount(null);
        setAdoptAddress(null);
        setNewPassword('');
        setPasswordConfirmation('');
        setPasswordRefusal(null);
    };

    const adoptWithPassword = async () => {
        if (readOnly || passwordSaving || !adoptAddress || passwordRequestRef.current) return;
        if (!passwordAcceptable(newPassword, 'mailbox') || newPassword !== passwordConfirmation) return;
        const request = new AbortController();
        passwordRequestRef.current = request;
        const address = adoptAddress;
        let succeeded = false;
        setPasswordSaving(true);
        setPasswordRefusal(null);
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/accounts/adopt`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ address, password: newPassword }),
                signal: request.signal,
            });
            if (!res.ok) {
                // Said inside the window, by its code (the refusal names only
                // the address asked for).
                setPasswordRefusal(await readApiError(res));
                return;
            }
            succeeded = true;
            setRefusal(null);
            setShowForm(false);
            showToast('success', t('mail.adopt.done', { address }));
            reloadAccounts();
        } catch (error) {
            if (error instanceof DOMException && error.name === 'AbortError') return;
            setPasswordRefusal({ message: '' });
            reloadAccounts();
        } finally {
            if (passwordRequestRef.current === request) {
                passwordRequestRef.current = null;
                setNewPassword('');
                setPasswordConfirmation('');
                setPasswordSaving(false);
                if (succeeded) setAdoptAddress(null);
            }
        }
    };

    const rotateAccountPassword = async () => {
        if (readOnly || passwordSaving || !passwordAccount || passwordRequestRef.current) return;
        if (!passwordAcceptable(newPassword, 'mailbox') || newPassword !== passwordConfirmation) return;

        const request = new AbortController();
        passwordRequestRef.current = request;
        let succeeded = false;
        setPasswordSaving(true);
        setPasswordRefusal(null);
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/accounts/password`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ id: passwordAccount.id, new_password: newPassword }),
                signal: request.signal,
            });
            if (!res.ok) {
                const apiError = await readApiError(res);
                // Stable codes stay useful, but an untrusted server message is
                // not echoed on this secret-bearing path. Said once, inside
                // the dialogue that is still open.
                setPasswordRefusal({ ...apiError, message: '' });
                return;
            }
            succeeded = true;
            // alpha.128: a mailbox stopped for security sends again after this change.
            const text = await res.text();
            const resumed = /"sending_resumed":\s*true/.test(text);
            const resumePending = /"sending_resume_pending":\s*true/.test(text);
            // alpha.130: a stop set by hand stays after a password change.
            const stillPaused = /"sending_paused":\s*true/.test(text);
            showToast(stillPaused ? 'warning' : 'success', resumed ? `${t('mail.passwordUpdated')} ${t('mail.sendingResumed')}`
                : resumePending ? `${t('mail.passwordUpdated')} ${t('mail.sendingResumePending')}`
                : stillPaused ? `${t('mail.passwordUpdated')} ${t(role === 'admin' || role === 'reseller' ? 'mail.sendingStillPaused.manager' : 'mail.sendingStillPaused.customer')}`
                : t('mail.passwordUpdated'));
            invalidate('mail');
        } catch (error) {
            if (error instanceof DOMException && error.name === 'AbortError') return;
            setPasswordRefusal({ message: '' });
        } finally {
            // Clear submitted secrets after both success and failure. On a
            // failure the target stays visible so the user can safely retry,
            // but the password must be entered again.
            if (passwordRequestRef.current === request) {
                passwordRequestRef.current = null;
                setNewPassword('');
                setPasswordConfirmation('');
                setPasswordSaving(false);
                if (succeeded) setPasswordAccount(null);
            }
        }
    };

    const deleteForwarding = async (id: number, source: string) => {
        if (readOnly) return;
        await confirmAction({ message: t('mail.confirmDeleteForwarder', { name: source }), confirmLabel: t('common.delete'), tone: 'danger',
            action: async () => {
                try {
                    const res = await fetch(`/api/v1/domains/${domainId}/mail/forwardings?id=${id}`, { method: 'DELETE' });
                    if (!res.ok) { refuse(await readApiError(res), 'mail.deleteForwarderFailed'); return; }
                    setRefusal(null);
                    showToast('success', t('mail.forwarderDeleted'));
                    reloadForwardings();
                } catch {
                    // No answer: whether it changed is not known; the list is read again.
                    showToast('error', t('common.resultUnknown'));
                    reloadAccounts();
                    reloadForwardings();
                }
            },
        });
    };

    const listed = activeTab === 'accounts' ? accountsRead.remote : forwardingsRead.remote;
    // Copying mail from another server is offered beside "Create an address".
    const copyOffered = !readOnly && activeTab === 'accounts' && accountsRead.remote.state === 'known';
    const passwordInRange = passwordAcceptable(newPassword, 'mailbox');
    const passwordMatches = passwordConfirmation.length > 0 && newPassword === passwordConfirmation;

    if (backFor || (backAgain && showBackups)) {
        const known = accountsRead.remote.state === 'known' ? accountsRead.remote.value : null;
        return (
            <Suspense fallback={null}>
                <MailBack domainId={domainId} boxes={backFor ?? known?.map(({ id, address }) => ({ id, address })) ?? []} startJob={backFor ? '' : backJob}
                    onJob={(job) => { onBackJob?.(job); if (!job && !backFor && !known) setBackAgain(false); }}
                    onClose={() => { setBackFor(null); setBackAgain(false); onBackJob?.(''); setActiveTab('backups'); }} />
            </Suspense>
        );
    }
    if (remote) return <Suspense fallback={null}><MailRemote domainId={domainId} readOnly={readOnly} turnOn={remote === 'on'} onClose={() => setRemote('')} /></Suspense>;
    return (
        <div>
            <WebmailAccess domainId={domainId} />
            {/* The five tabs wrap on a narrow screen: a tab that runs off the
                edge cannot be reached on a phone.
                Beş sekme dar ekranda alt satıra geçer. */}
            <div className="mb-4 flex flex-wrap items-center gap-x-1 border-b border-border">
                <Tab active={activeTab === 'accounts'} onClick={() => setActiveTab('accounts')} label={t('mail.tab.accounts')} count={countOf(accountsRead.remote)} />
                <Tab active={activeTab === 'forwarding'} onClick={() => setActiveTab('forwarding')} label={t('mail.tab.forwarding')} count={countOf(forwardingsRead.remote)} />
                <Tab active={activeTab === 'auth'} onClick={() => setActiveTab('auth')} label={t('mailauth.tab')} />
                <Tab active={activeTab === 'settings'} onClick={() => setActiveTab('settings')} label={t('mail.tab.settings')} />
                {showBackups && <Tab active={activeTab === 'backups'} onClick={() => setActiveTab('backups')} label={t('nav.mailBackups')} />}
            </div>

            {activeTab === 'auth' ? (
                <>
                    <DeliverabilityCard domainId={domainId} admin={role === 'admin'} />
                    <MailAuthPanel domainId={domainId} readOnly={readOnly} />
                </>
            ) : activeTab === 'settings' ? (
                <>
                    <MailSettingsPanel domainId={domainId} domainName={domainName} readOnly={readOnly} admin={role === 'admin'} />
                    <Suspense fallback={null}><DomainMailOptions domainId={domainId} domainName={domainName} readOnly={readOnly} /></Suspense>
                </>
            ) : activeTab === 'backups' ? (
                <Suspense fallback={null}><DomainMailBackups domainId={domainId} readOnly={readOnly} onBringBack={setBackFor} onRemote={(turnOn) => setRemote(turnOn ? 'on' : 'open')} /></Suspense>
            ) : (
                <>
            {/* One row: the count, and under it the copy tool's hint; the actions at
                the right. On a phone the actions take the width and the hint
                follows them (24 Dec 2026).
                Tek satır: sayı, altında kopyalama ipucu; işlemler sağda. */}
            <div className={copyOffered ? 'mb-3 grid gap-x-6 gap-y-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:gap-y-0.5' : 'mb-3 flex min-h-[2.25rem] items-center justify-between gap-3'} data-mail-toolbar="">
                {/* The total is the server's; while the list is not known
                    there is no total to state.
                    Toplam sunucunundur; liste bilinmezken toplam yoktur. */}
                <span className={`text-xs text-fg-muted${copyOffered ? ' sm:self-end' : ''}`}>{listed.state === 'known' ? (listed.value.length === 1 ? t('common.itemsTotalOne') : t('common.itemsTotal', { n: listed.value.length })) : ''}</span>
                {!readOnly && (
                    <div className={copyOffered ? 'flex flex-col gap-2 max-sm:[&>button]:justify-center sm:row-span-2 sm:flex-row-reverse sm:items-center' : ''}>
                        <Button variant="primary" icon={Plus} disabled={listed.state !== 'known'} onClick={() => {
                            if (activeTab === 'forwarding') setForwardStart({ destinations: [] });
                            setShowForm((s) => !s);
                        }}>
                            {activeTab === 'accounts' ? t('mail.addAccount') : t('mail.addForwarder')}
                        </Button>
                        {copyOffered && <Suspense fallback={null}><MailCopyOpen onOpen={() => setCopyFor({ accountId: 0, at: Date.now() })} /></Suspense>}
                    </div>
                )}
                {copyOffered && <Suspense fallback={null}><MailCopyHint /></Suspense>}
            </div>

            <ErrorBanner className="mb-4" error={refusal?.problem ?? null} sentence={refusal?.sentence} />
            {/* alpha.144: a mailbox on the server without a row; the administrator may adopt it. */}
            {!readOnly && refusal?.problem.code === 'MAIL_ACCOUNT_ON_SERVER_ONLY' && refusal.problem.reason === 'admin' && refusal.problem.vars?.address && (
                <div className="-mt-2 mb-4" data-mail-adopt="">
                    <Button onClick={() => openAdopt(refusal.problem.vars?.address ?? '')}>{t('mail.adopt.action')}</Button>
                </div>
            )}
            {/* 20 Dec 2026: copy mail from another server, and the last copy's
                line (its own lazily loaded part).
                Başka sunucudan posta kopyalama ve son kopyalamanın satırı. */}
            {activeTab === 'accounts' && accountsRead.remote.state === 'known' && (
                <Suspense fallback={null}>
                    <MailCopySection domainId={domainId} domainName={domainName} readOnly={readOnly}
                        accounts={accountsRead.remote.value} onMailboxesChanged={reloadAccounts}
                        copyFor={copyFor} onCopyForTaken={clearCopyFor} />
                </Suspense>
            )}
            {!readOnly && showForm && activeTab === 'forwarding' && forwardingsRead.remote.state === 'known' && (
                <Suspense fallback={<Checking label={t('mail.forwarders.checking')} />}>
                    <MailForwardingForm key={`${forwardStart.id ?? 'new'}:${forwardStart.source ?? ''}:${forwardStart.destinations.join(',')}`}
                        domainId={domainId} domainName={domainName} start={forwardStart} forwardings={forwardingsRead.remote.value}
                        mailboxes={accountsRead.remote.state === 'known' ? accountsRead.remote.value.map((a) => a.address) : null}
                        onClose={() => setShowForm(false)} />
                </Suspense>
            )}
            {!readOnly && showForm && activeTab === 'accounts' && listed.state === 'known' && (
                <div className="mb-4 rounded-lg border border-border bg-surface-2/50 p-4">
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                            <label>
                                <span className="mb-1 block text-xs text-fg-muted">{t('mail.username')}</span>
                                <div className="field-lg flex items-center rounded-lg border border-border bg-surface focus-within:border-primary focus-within:ring-2 focus-within:ring-primary/30">
                                    <input value={user} onChange={(e) => setUser(e.target.value)} placeholder="info" className="field-full min-w-0 flex-1 bg-transparent px-3 py-2 text-sm text-fg outline-none" />
                                    <span className="whitespace-nowrap px-2 text-sm text-fg-subtle">@{domainName}</span>
                                </div>
                            </label>
                            <label>
                                <span className="mb-1 block text-xs text-fg-muted">{t('mail.password')}</span>
                                <PasswordInput value={pass} onChange={setPass} field="mailbox" maxLength={1024} />
                            </label>
                            <div>
                                <span className="mb-1 block text-xs text-fg-muted">{t('mail.quota')}</span>
                                <MailboxSizeField value={quota} onChange={setQuota} label={t('mail.quota')} />
                            </div>
                        </div>
                    <div className="mt-3 flex flex-wrap items-center justify-end gap-2">
                        {createMissing.length > 0 && <p id="mail-create-reason" className="mr-auto text-sm text-fg" data-blocked-reason="">{t('mail.create.missing', { fields: createMissing.join(', ') })}</p>}
                        <Button variant="secondary" onClick={() => setShowForm(false)}>
                            {t('mail.cancel')}
                        </Button>
                        <Button variant="primary" icon={Plus} disabled={createMissing.length > 0 || createPasswordWeak} aria-describedby={createMissing.length > 0 ? 'mail-create-reason' : undefined} onClick={createAccount}>
                            {t('mail.create')}
                        </Button>
                    </div>
                </div>
            )}

            {activeTab === 'accounts' ? (
                <RemoteGate
                    remote={accountsRead.remote}
                    checking={t('mail.accounts.checking')}
                    failed={t('mail.accounts.unknown')}
                    onRetry={() => void accountsRead.retry()}
                    busy={accountsRead.reading}
                    className="min-h-[2.75rem]"
                >
                    {({ value: accounts, observedAt, stale }) => (accounts.length === 0 ? (
                        <KnownEmpty of={{ value: accounts, observedAt }} icon={Mail} title={t('mail.emptyAccounts')} />
                    ) : (
                        <>
                            {quotaStatus && !quotaStatus.plugin_enabled && (
                                <p className="mb-3 flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                                    <Info className="mt-0.5 h-3.5 w-3.5 shrink-0 text-warning" />
                                    {t('mail.quotaNotEnforced')}
                                </p>
                            )}
                            {quotaRead.remote.state === 'unknown' && (
                                <CouldNotCheck className="mb-3" text={t('mail.quota.unknown')} onRetry={() => void quotaRead.retry()} busy={quotaRead.reading} />
                            )}
                            <Suspense fallback={null}><OutgoingNotice domainId={domainId} /></Suspense>
                        {!readOnly && selected.size > 0 && (
                            <div className="mb-3 flex flex-wrap items-center gap-2 rounded-lg border border-border bg-surface-2/50 p-2 text-sm" data-mail-bulk={selected.size}>
                                <span className="px-1 text-fg">{t('mail.bulk.selected', { n: selected.size })}</span>
                                {limitsOn && <Button type="button" disabled={stale} onClick={() => setBulkLimitOpen((open) => !open)}>{t('mail.bulk.limit')}</Button>}
                                <Button type="button" disabled={stale} onClick={() => void bulkEmpty(accounts)}>{t('mail.bulk.empty')}</Button>
                                <Button type="button" variant="danger" disabled={stale} onClick={() => void bulkDelete(accounts)}>{t('mail.bulk.delete')}</Button>
                                <Button type="button" onClick={() => setSelected(new Set())}>{t('mail.cancel')}</Button>
                                {limitsOn && bulkLimitOpen && (
                                    <span className="flex w-full flex-wrap items-center gap-2">
                                        <select className={`${inputClass} field-sm`} value={bulkMode} onChange={(event) => setBulkMode(event.target.value as typeof bulkMode)} aria-label={t('mail.bulk.limit')}>
                                            <option value="default">{t('mail.bulk.modeDefault')}</option>
                                            <option value="custom">{t('mail.bulk.modeCustom')}</option>
                                            <option value="unlimited">{t('mail.bulk.modeUnlimited')}</option>
                                        </select>
                                        {bulkMode === 'custom' && (
                                            <input type="number" min={1} value={bulkPerHour} aria-label={t('mail.bulk.perHour')}
                                                onChange={(event) => setBulkPerHour(Math.max(1, parseInt(event.target.value, 10) || 1))} className={`${inputClass} field-xs`} />
                                        )}
                                        <Button type="button" variant="primary" onClick={() => void bulkLimit(accounts)}>{t('mail.bulk.apply')}</Button>
                                    </span>
                                )}
                            </div>
                        )}
                        {/* On a phone each mailbox is a card: its facts, then its actions
                            in words across the width (alpha.135; no sideways scrolling).
                            Telefonda her kutu bir karttır; işlemleri genişlik boyunca. */}
                        <div className="overflow-x-auto rounded-lg border border-border">
                            <table className="w-full text-sm max-sm:block">
                                <thead className="max-sm:block">
                                    <tr className="border-b border-border text-left text-xs font-semibold text-fg-muted max-sm:flex">
                                        {!readOnly && (
                                            <th className="w-8 py-2.5 pl-4 max-sm:w-auto max-sm:px-4">
                                                <input type="checkbox" className="h-4 w-4" aria-label={t('mail.bulk.selectAll')} disabled={stale}
                                                    checked={accounts.length > 0 && accounts.every((a) => selected.has(a.id))}
                                                    onChange={(event) => setSelected(event.target.checked ? new Set(accounts.map((a) => a.id)) : new Set())} />
                                            </th>
                                        )}
                                        <th className="px-4 py-2.5 max-sm:hidden">{t('mail.col.address')}</th>
                                        <th className="px-4 py-2.5 max-sm:hidden">{t('mail.col.quota')}</th>
                                        <th className="w-44 px-4 py-2.5 max-sm:hidden">{t('mail.col.usage')}</th>
                                        <th className="px-4 py-2.5 max-sm:hidden" />
                                    </tr>
                                </thead>
                                <tbody className="max-sm:block">
                                    {accounts.map((a) => {
                                        const usage = quotaStatus?.usages.find((u) => u.email === a.address);
                                        const usedMB = usage?.available ? usage.used_kb / 1024 : null;
                                        const noLimit = a.quota_mb === MAILBOX_NO_LIMIT;
                                        const sizeText = noLimit ? t('mail.size.noLimit') : mailboxSizeText(a.quota_mb, locale);
                                        return (
                                            <Fragment key={a.id}>
                                            <tr className="border-b border-border last:border-0 hover:bg-surface-2/60 max-sm:flex max-sm:flex-wrap max-sm:items-start max-sm:gap-x-3 max-sm:gap-y-1.5 max-sm:p-4">
                                                {!readOnly && (
                                                    <td className="w-8 py-2.5 pl-4 max-sm:w-auto max-sm:p-0">
                                                        <input type="checkbox" className="h-4 w-4" checked={selected.has(a.id)} disabled={stale}
                                                            aria-label={t('mail.bulk.select', { name: a.address })} onChange={() => toggleSelected(a.id)} />
                                                    </td>
                                                )}
                                                <td className="px-4 py-2.5 max-sm:min-w-0 max-sm:flex-1 max-sm:p-0">
                                                    <span className="flex min-w-0 items-center gap-2 font-medium text-fg">
                                                        <AtSign className="h-4 w-4 shrink-0 text-fg-subtle" />
                                                        <span className="min-w-0 [overflow-wrap:anywhere]">{a.address}</span>
                                                    </span>
                                                    {/* alpha.128 (G20): the addresses that deliver here, under the mailbox. */}
                                                    {(() => {
                                                        const known = forwardingsRead.remote.state === 'known' ? forwardingsRead.remote.value : [];
                                                        const aliases = known.filter((f) => forwardDestinations(f).includes(a.address) && f.source !== a.address);
                                                        if (aliases.length === 0 && readOnly) return null;
                                                        return (
                                                            <span className="mt-0.5 block text-xs text-fg-muted" data-mail-aliases={a.address}>
                                                                {aliases.length > 0 && <>{t('mail.aliases.label')} {aliases.map((f) => f.source).join(', ')}</>}
                                                                {!readOnly && !stale && (
                                                                    <button type="button" className="ml-1 rounded px-1 text-primary hover:bg-surface-2" onClick={() => { setForwardFor({ destinations: [a.address] }); setActiveTab('forwarding'); }}>
                                                                        {t('mail.aliases.add')}
                                                                    </button>
                                                                )}
                                                            </span>
                                                        );
                                                    })()}
                                                    {/* 20 Dec 2026: where this mailbox's mail is forwarded, in one short line. */}
                                                    {(() => {
                                                        const forwarded = mailboxForwardSay(knownForwardings, a.address);
                                                        return forwarded && <span className="mt-0.5 block text-xs text-fg-muted" data-mail-forwarded={a.address}>{t(forwarded.key, forwarded.vars)}</span>;
                                                    })()}
                                                    <Suspense fallback={null}>
                                                        <OutgoingRowLine domainId={domainId} accountId={a.id} />
                                                    </Suspense>
                                                </td>
                                                <td className="px-4 py-2.5 text-fg-muted max-sm:basis-full max-sm:p-0">
                                                    {!readOnly && !stale && editingQuota === a.id ? (
                                                        <span className="flex flex-wrap items-start gap-2">
                                                            <MailboxSizeField value={quotaDraft} onChange={setQuotaDraft} label={t('mail.editQuota')} autoFocus
                                                                onEnter={() => void saveQuota(a.id)} />
                                                            <Button variant="primary" disabled={draftToMb(quotaDraft) === null || draftToMb(quotaDraft) === a.quota_mb} onClick={() => saveQuota(a.id)}>
                                                                {t('mail.saveQuota')}
                                                            </Button>
                                                            <Button onClick={() => setEditingQuota(null)}>{t('mail.cancel')}</Button>
                                                        </span>
                                                    ) : (
                                                        <span className="flex items-center gap-1.5 whitespace-nowrap">
                                                            <span data-mailbox-size-text={a.quota_mb}>{sizeText}</span>
                                                            {!readOnly && (
                                                                <button
                                                                    disabled={stale}
                                                                    onClick={() => {
                                                                        setEditingQuota(a.id);
                                                                        setQuotaDraft(sizeDraft(a.quota_mb));
                                                                    }}
                                                                    title={t('mail.editQuota')}
                                                                    aria-label={t('mail.editQuota')}
                                                                    className="rounded p-1.5 text-fg-subtle hover:bg-surface-2 hover:text-fg disabled:pointer-events-none disabled:opacity-50"
                                                                >
                                                                    <Pencil className="h-3.5 w-3.5" />
                                                                </button>
                                                            )}
                                                        </span>
                                                    )}
                                                </td>
                                                <td className="px-4 py-2.5 max-sm:basis-full max-sm:p-0">
                                                    {usedMB !== null ? (
                                                        <div className="flex items-center gap-2">
                                                            {!noLimit && (
                                                                <div className="w-20">
                                                                    <UsageBar percent={(usedMB / a.quota_mb) * 100} />
                                                                </div>
                                                            )}
                                                            <span className="whitespace-nowrap text-xs text-fg-muted" data-mailbox-used="">
                                                                {noLimit ? t('mail.size.usedNoLimit', { used: mailboxSizeText(usedMB, locale) }) : `${mailboxSizeText(usedMB, locale)} / ${sizeText}`}
                                                            </span>
                                                        </div>
                                                    ) : (
                                                        // Usage that is still being read, could not be
                                                        // read, or that the server has none for.
                                                        // Hâlâ okunan, okunamayan ya da sunucunun
                                                        // tutmadığı kullanım.
                                                        <span className="text-xs text-fg-muted">
                                                            {quotaRead.remote.state === 'loading' ? '…' : quotaRead.remote.state === 'unknown' ? t('mail.usageUnknown') : '—'}
                                                        </span>
                                                    )}
                                                </td>
                                                <td className="px-4 py-2.5 text-right max-sm:basis-full max-sm:p-0 max-sm:pt-2">
                                                    <MailboxActions account={a} webmail={webmail} readOnly={readOnly} stale={stale} limitsOn={limitsOn}
                                                        onConnection={() => setConnectionFor(a.address)} onPassword={() => openPasswordDialog(a)} onRecovery={() => setRecoveryAccount(a)} onAutoreply={() => setAutoreplyAccount(a)}
                                                        onForward={() => openForward(a.address)} onLimit={() => setLimitAccount(a)} onEmpty={() => void emptyAccount(a)} onDelete={() => void deleteAccount(a.id, a.address)}
                                                        onCopyMail={() => setCopyFor({ accountId: a.id, at: Date.now() })} />
                                                </td>
                                            </tr>
                                            {/* A mailbox whose sending was stopped: its state and its way out, the row's whole width. */}
                                            <Suspense fallback={null}>
                                                <OutgoingPausedRow domainId={domainId} accountId={a.id} columns={readOnly ? 4 : 5} readOnly={readOnly} onChangePassword={() => openPasswordDialog(a)} />
                                            </Suspense>
                                            </Fragment>
                                        );
                                    })}
                                </tbody>
                            </table>
                        </div>
                        <Suspense fallback={null}>
                            <MailDeliveryLookup domainId={domainId} />
                        </Suspense>
                        </>
                    ))}
                </RemoteGate>
            ) : (
                <RemoteGate
                    remote={forwardingsRead.remote}
                    checking={t('mail.forwarders.checking')}
                    failed={t('mail.forwarders.unknown')}
                    onRetry={() => void forwardingsRead.retry()}
                    busy={forwardingsRead.reading}
                    className="min-h-[2.75rem]"
                >
                    {({ value: forwardings, observedAt, stale }) => (forwardings.length === 0 ? (
                        <KnownEmpty of={{ value: forwardings, observedAt }} icon={ArrowRight} title={t('mail.emptyForwarders')} />
                    ) : (
                <div className="overflow-x-auto rounded-lg border border-border">
                    <table className="w-full text-sm">
                        <thead>
                            <tr className="border-b border-border text-left text-xs font-semibold text-fg-muted">
                                <th className="px-4 py-2.5">{t('mail.source')}</th>
                                <th className="px-4 py-2.5">{t('mail.col.forwardsTo')}</th>
                                <th className="px-4 py-2.5" />
                            </tr>
                        </thead>
                        <tbody>
                            {forwardings.map((f) => (
                                <tr key={f.id} className="border-b border-border last:border-0 hover:bg-surface-2/60">
                                    <td className="px-4 py-2.5 font-medium text-fg">{f.source}</td>
                                    <td className="px-4 py-2.5">
                                        {/* Where its mail goes, and whether the mailbox keeps it, in one sentence. */}
                                        <span className="flex items-start gap-2 text-fg-muted" data-forward-row={f.id}>
                                            <ArrowRight className="mt-0.5 h-4 w-4 shrink-0 text-fg-subtle" />
                                            <span className="min-w-0 [overflow-wrap:anywhere]">{(() => { const say = forwardRowSay(f); return t(say.key, say.vars); })()}</span>
                                        </span>
                                    </td>
                                    <td className="whitespace-nowrap px-4 py-2.5 text-right">
                                        {!readOnly && (
                                            <span className="inline-flex items-center gap-1">
                                                <Button type="button" disabled={stale} aria-label={t('mfwd.changeNamed', { name: f.source })}
                                                    onClick={() => { setForwardStart(forwardStartOf(f)); setShowForm(true); }}>
                                                    {t('mfwd.change')}
                                                </Button>
                                                <DeleteBtn disabled={stale} label={t('mail.deleteForwarderNamed', { name: f.source })} onClick={() => deleteForwarding(f.id, f.source)} />
                                            </span>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                    ))}
                </RemoteGate>
            )}
                </>
            )}

            {connectionFor && (
                <Suspense fallback={null}>
                    <MailboxConnectionDialog domainId={domainId} domainName={domainName} address={connectionFor} readOnly={readOnly} onClose={() => setConnectionFor(null)} />
                </Suspense>
            )}
            {recoveryAccount && !readOnly && (
                <Suspense fallback={null}>
                    <MailboxRecoveryDialog
                        domainId={domainId}
                        accountId={recoveryAccount.id}
                        address={recoveryAccount.address}
                        onClose={() => setRecoveryAccount(null)}
                    />
                </Suspense>
            )}
            {limitAccount && !readOnly && (
                <Suspense fallback={null}>
                    <OutgoingLimitDialog domainId={domainId} accountId={limitAccount.id} address={limitAccount.address} onClose={() => setLimitAccount(null)} />
                </Suspense>
            )}
            {autoreplyAccount && !readOnly && (
                <MailAutoresponderDialog
                    domainId={domainId}
                    accountId={autoreplyAccount.id}
                    address={autoreplyAccount.address}
                    onClose={() => setAutoreplyAccount(null)}
                />
            )}
            {adoptAddress && !readOnly && (
                <Dialog
                    id="mail-adopt-dialog"
                    icon={KeyRound}
                    width="sm"
                    busy={passwordSaving}
                    onDismiss={closePasswordDialog}
                    noValidate
                    onSubmit={(event) => {
                        event.preventDefault();
                        void adoptWithPassword();
                    }}
                    title={t('mail.adopt.title', { address: adoptAddress })}
                    description={t('mail.adopt.body')}
                    actions={
                        <>
                            <Button type="button" onClick={closePasswordDialog} disabled={passwordSaving}>
                                {t('common.cancel')}
                            </Button>
                            <Button type="submit" variant="primary" icon={KeyRound} disabled={passwordSaving || !passwordInRange || !passwordMatches}>
                                {passwordSaving ? t('mail.passwordDialog.saving') : t('mail.adopt.action')}
                            </Button>
                        </>
                    }
                >
                    <div className="space-y-3">
                        <label className="block">
                            <span className="mb-1 block text-xs text-fg-muted">{t('mail.passwordDialog.new')}</span>
                            <PasswordInput field="mailbox" value={newPassword} onChange={setNewPassword} onGenerated={setPasswordConfirmation}
                                maxLength={1024} autoComplete="new-password" required autoFocus disabled={passwordSaving}
                                aria-invalid={newPassword.length > 0 && !passwordInRange} />
                        </label>
                        <label className="block">
                            <span className="mb-1 block text-xs text-fg-muted">{t('mail.passwordDialog.confirm')}</span>
                            <PasswordInput value={passwordConfirmation} onChange={setPasswordConfirmation} maxLength={1024} autoComplete="new-password"
                                required disabled={passwordSaving} aria-invalid={passwordConfirmation.length > 0 && !passwordMatches} />
                        </label>
                        {passwordConfirmation.length > 0 && !passwordMatches && (
                            <p role="alert" className="text-xs text-danger">{t('mail.passwordDialog.mismatch')}</p>
                        )}
                        <ErrorBanner error={passwordRefusal} sentence="mail.createFailed" />
                    </div>
                </Dialog>
            )}
            {passwordAccount && !readOnly && (
                <Dialog
                    id="mail-password-dialog"
                    icon={KeyRound}
                    width="sm"
                    busy={passwordSaving}
                    onDismiss={closePasswordDialog}
                    noValidate
                    onSubmit={(event) => {
                        event.preventDefault();
                        void rotateAccountPassword();
                    }}
                    title={t('mail.passwordDialog.title')}
                    description={
                        <>
                            {t('mail.passwordDialog.account')}: <strong className="break-all font-medium text-fg">{passwordAccount.address}</strong>
                        </>
                    }
                    // The session warning describes the dialogue as much as the
                    // account does, so it is announced with it.
                    // Oturum uyarisi, hesap kadar bu diyalogu tanimlar.
                    extraDescribedBy="mail-password-session-warning"
                    actions={
                        <>

                            <Button type="button" onClick={closePasswordDialog} disabled={passwordSaving}>
                                {t('common.cancel')}
                            </Button>
                            <Button
                                type="submit"
                                variant="primary"
                                icon={KeyRound}
                                disabled={readOnly || passwordSaving || !passwordInRange || !passwordMatches}
                            >
                                {passwordSaving ? t('mail.passwordDialog.saving') : t('mail.passwordDialog.submit')}
                            </Button>
                        </>
                    }
                >
                    <div className="space-y-3">
                        <label className="block">
                            <span className="mb-1 block text-xs text-fg-muted">{t('mail.passwordDialog.new')}</span>
                            <PasswordInput
                                field="mailbox"
                                value={newPassword}
                                onChange={setNewPassword}
                                onGenerated={setPasswordConfirmation}
                                maxLength={1024}
                                autoComplete="new-password"
                                required
                                autoFocus
                                disabled={passwordSaving}
                                aria-invalid={newPassword.length > 0 && !passwordInRange}
                            />
                        </label>
                        <label className="block">
                            <span className="mb-1 block text-xs text-fg-muted">{t('mail.passwordDialog.confirm')}</span>
                            <PasswordInput
                                value={passwordConfirmation}
                                onChange={setPasswordConfirmation}
                                maxLength={1024}
                                autoComplete="new-password"
                                required
                                disabled={passwordSaving}
                                aria-invalid={passwordConfirmation.length > 0 && !passwordMatches}
                                aria-describedby={passwordConfirmation.length > 0 && !passwordMatches ? 'mail-password-mismatch' : undefined}
                            />
                        </label>
                        <ErrorBanner error={passwordRefusal} sentence="mail.passwordUpdateFailed" />
                        {passwordConfirmation.length > 0 && !passwordMatches && (
                            <p id="mail-password-mismatch" role="alert" className="text-xs text-danger">
                                {t('mail.passwordDialog.mismatch')}
                            </p>
                        )}
                        <p id="mail-password-session-warning" className="flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                            <Info className="mt-0.5 h-3.5 w-3.5 shrink-0 text-warning" aria-hidden="true" />
                            {t('mail.passwordDialog.sessionWarning')}
                        </p>
                    </div>
                </Dialog>
            )}
        </div>
    );
}

// A mailbox row's actions in words (alpha.135; drawing D7): "Webmail" opens
// webmail with the mailbox's address filled in, only when webmail works;
// "Password…" next to it; the rest in the "More" menu, the destructive ones
// last. alpha.138: "Connection settings…" is the menu's first entry; it only
// reads, so it is never off, and a list that only reads (no "Password…", no
// menu) shows it beside "Webmail" instead: a menu of one entry hides it.
// Posta kutusu satırının işlemleri sözcükle: Web posta (çalışıyorsa) ve
// Parola…; gerisi Diğer menüsünde, ilki Bağlantı bilgileri…, silenler en sonda.
function MailboxActions({ account, webmail, readOnly, stale, limitsOn, onConnection, onPassword, onRecovery, onAutoreply, onForward, onLimit, onEmpty, onDelete, onCopyMail }: {
    account: EmailAccount; webmail: string | null; readOnly: boolean; stale: boolean; limitsOn: boolean; onConnection: () => void;
    onPassword: () => void; onRecovery: () => void; onAutoreply: () => void; onForward: () => void; onLimit: () => void; onEmpty: () => void; onDelete: () => void;
    onCopyMail: () => void;
}) {
    const { t } = useI18n();
    const link = webmailSignInURL(webmail, account.address);
    const open: RowAction | null = link ? { id: 'webmail', label: t('mail.row.webmail'), icon: ExternalLink, href: link } : null;
    const connection: RowAction = { id: 'connection', label: t('mail.row.connection'), icon: Server, onSelect: onConnection };
    if (readOnly) return <RowActions name={account.address} actions={open ? [open, connection] : [connection]} />;
    const password: RowAction = { id: 'password', label: t('mail.row.password'), icon: KeyRound, onSelect: onPassword, disabled: stale };
    const more: RowAction[] = [
        connection,
        { id: 'recovery', label: t('mail.row.recovery'), icon: LifeBuoy, onSelect: onRecovery, disabled: stale },
        { id: 'autoreply', label: t('mail.row.autoreply'), icon: CalendarClock, onSelect: onAutoreply, disabled: stale },
        // 20 Dec 2026: the forwarding form with this mailbox as the forwarded address.
        { id: 'forward', label: t('mail.row.forward'), icon: ArrowRight, onSelect: onForward, disabled: stale },
        ...(limitsOn ? [{ id: 'limit', label: t('mail.row.limit'), icon: Send, onSelect: onLimit, disabled: stale }] : []),
        // 20 Dec 2026: the copy window for this one mailbox.
        { id: 'copy-mail', label: t('mail.row.copyMail'), icon: Copy, onSelect: onCopyMail, disabled: stale },
        { id: 'empty', label: t('mail.row.empty'), icon: Eraser, onSelect: onEmpty, disabled: stale, danger: true },
        { id: 'delete', label: t('mail.row.delete'), icon: Trash2, onSelect: onDelete, disabled: stale, danger: true },
    ];
    return <RowActions name={account.address} actions={open ? [open, password] : [password]} more={more} />;
}

function Tab({ active, onClick, label, count }: { active: boolean; onClick: () => void; label: string; count?: number | string }) {
    return (
        <button
            onClick={onClick}
            className={`-mb-px flex items-center gap-2 border-b-2 px-3 py-2.5 text-sm font-medium ${
                active ? 'border-primary text-primary' : 'border-transparent text-fg-muted hover:text-fg'
            }`}
        >
            {label}
            {count !== undefined && (
                <span className="rounded-full bg-surface-2 px-1.5 py-0.5 text-xs text-fg-muted">{count}</span>
            )}
        </button>
    );
}

function DeleteBtn({ onClick, disabled, label }: { onClick: () => void; disabled?: boolean; label: string }) {
    return (
        <button
            onClick={onClick}
            disabled={disabled}
            aria-label={label}
            title={label}
            className="rounded-md p-1.5 text-fg-subtle hover:bg-surface-2 hover:text-danger disabled:pointer-events-none disabled:opacity-50"
        >
            <Trash2 className="h-4 w-4" aria-hidden="true" />
        </button>
    );
}


// One traffic-light card for "will it land in the inbox": PTR, HELO, TLS,
// port 25, SPF/DKIM/DMARC, blacklists, mail certificate, DNSSEC. PTR cannot
// be fixed here — the card spells out what to enter at the hosting provider.
// "Gelen kutusuna düşer mi" için tek trafik-ışığı kartı. PTR buradan
// düzeltilemez — kart, barındırma sağlayıcısında ne girileceğini yazar.
interface MailHealth {
    overall: string;
    server_ip: string;
    expected_ptr: string;
    checks: { id: string; status: string; detail?: string; items?: string[] }[];
    /** alpha.127: when this check ran; rechecking = it runs again behind the card. */
    checked_at?: string;
    rechecking?: boolean;
    /** Each address mail leaves from by itself; absent from an older server part. */
    addresses?: SendingAddress[] | null;
    host_records?: MailHostRecord[] | null;
    spf_ipv6?: SPFMissesIPv6 | null;
    host_added?: MailHostRecord | null;
}

function decodeMailHealth(raw: unknown): MailHealth {
    const health = raw as Partial<MailHealth> | null;
    if (!health || typeof health.overall !== 'string' || !Array.isArray(health.checks)) throw new Error('mail health');
    return health as MailHealth;
}

export function DeliverabilityCard({ domainId, admin }: { domainId: number; admin: boolean }) {
    const { t, locale } = useI18n();
    // The checks are read from the server. While they are read the card says
    // so; when they could not be read it says that, with Retry, instead of
    // vanishing as it did before 9 Oct 2026.
    // Denetimler sunucudan okunur. Okunamadıklarında kart bunu Tekrar dene ile
    // söyler; önceden kaybolurdu.
    const healthURL = `/api/v1/domains/${domainId}/mail/health`;
    const { remote, reading, retry } = useRemote(healthURL, decodeMailHealth);
    const shown = lastKnown(remote);
    useRereadWhileRechecking(shown?.value.rechecking === true, shown?.observedAt, () => void retry());
    if (remote.state !== 'known') {
        return (
            <section className="mb-5 rounded-xl border border-border bg-surface p-5">
                <h3 className="mb-3 text-sm font-semibold text-fg">{t('mail.health.title')}</h3>
                {remote.state === 'loading'
                    ? <Checking label={t('mail.healthChecking')} />
                    : <CouldNotCheck text={t('mail.healthUnknown')} onRetry={() => void retry()} busy={reading} />}
            </section>
        );
    }
    const data = remote.value;

    const tone: Record<string, string> = {
        ok: 'bg-success', warn: 'bg-warning', fail: 'bg-danger', unknown: 'bg-fg-subtle',
    };
    const addresses = data.addresses ?? [];
    const ptr = addresses.length === 0 ? data.checks.find((c) => c.id === 'ptr') : undefined;
    // Two addresses, two lines: each is named by its family then.
    const lineName = (id: string) => (addresses.length > 0 && (id === 'ptr' || id === 'ptr6')
        ? t('mail.health.ptrOf', { family: id === 'ptr6' ? 'IPv6' : 'IPv4' })
        : t(`mail.health.${id}` as Parameters<typeof t>[0]));
    // alpha.133: the blocklist line says listed, or could not be checked and
    // why (a grey dot that never colours the card), in words, not codes.
    const rbl = data.checks.find((c) => c.id === 'rbl');
    const rblSays = rbl ? rblSentence(t, { status: rbl.status, code: rbl.detail, items: rbl.items }, admin) : null;

    return (
        <section className="mb-5 rounded-xl border border-border bg-surface p-5">
            <div className="mb-3 flex items-center gap-2">
                <span className={`h-2.5 w-2.5 rounded-full ${tone[data.overall]}`} />
                <h3 className="text-sm font-semibold text-fg">{t('mail.health.title')}</h3>
            </div>
            {/* The last verified check while it runs again: said, with its time. */}
            {data.rechecking && data.checked_at && (
                <p role="status" className="mb-2 text-xs text-fg-muted">
                    {t('mail.health.rechecking', { time: formatTime(new Date(data.checked_at), locale, { timeStyle: 'medium' }) })}
                </p>
            )}
            <div className="grid grid-cols-1 gap-x-6 gap-y-1.5 sm:grid-cols-2">
                {data.checks.map((c) => (
                    <div key={c.id} className="flex items-center gap-2 text-sm">
                        <span className={`h-2 w-2 shrink-0 rounded-full ${tone[c.status] ?? 'bg-fg-subtle'}`} />
                        <span className="text-fg">{lineName(c.id)}</span>
                        {c.detail && c.id !== 'rbl' && !(c.id === 'spf' && data.spf_ipv6) && <span className="truncate text-xs text-fg-subtle">{c.detail}</span>}
                    </div>
                ))}
            </div>
            <MailSendingAddresses
                healthURL={healthURL}
                expected={data.expected_ptr}
                addresses={addresses}
                hostRecords={data.host_records ?? []}
                spf={data.spf_ipv6 ?? null}
                added={data.host_added}
                admin={admin}
            />
            {ptr && ptr.status !== 'ok' && ptr.status !== 'unknown' && (
                <p className="mt-3 rounded-lg bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                    {t('mail.health.ptrFix', { ip: data.server_ip, host: data.expected_ptr })}
                </p>
            )}
            {rblSays && (
                <p className={`mt-3 rounded-lg px-3 py-2 text-xs text-fg-muted ${rbl?.status === 'fail' ? 'bg-warning-mark/20' : 'border border-border'}`} data-rbl-say={rbl?.status}>
                    {rblSays}
                </p>
            )}
        </section>
    );
}
