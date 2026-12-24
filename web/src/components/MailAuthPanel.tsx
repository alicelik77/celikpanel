import { useEffect, useRef, useState } from 'react';
import { ShieldCheck, KeyRound, FileCheck2, Copy, Plus, Info, RefreshCw, type LucideIcon } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { useAuth } from '../auth/AuthContext';
import { useNavigate } from '../router';
import type { TranslationKey } from '../i18n/en';
import { Button, ErrorBanner, RemoteGate, ResultUnknown, StatusDot, inputClass } from './ui';
import { invalidate, useRefreshEvery, useRemote } from '../lib/remote';
import { useLostAnswer, type LostAnswerHandle } from '../lib/lostAnswer';
import { readApiError, type ApiError } from '../lib/apiError';
import { useRefusal } from '../lib/useRefusal';
import { spfProblemText } from '../lib/spfProblem';

interface AuthRecord {
    name: string;
    recommended: string;
    zone_value: string;
    dns_value: string;
    resolved: boolean;
    /** served: in this server's zone and answered by its own DNS, while the
     *  public lookup from this server could not read the name (run 4).
     *  incomplete: a policy without an address of this server; review: one the
     *  owner has to look at (`problem`). */
    status: 'ok' | 'served' | 'pending' | 'missing' | 'no_key' | 'incomplete' | 'review';
    /** The policy, or policies, the status is about. */
    current?: string[];
    /** What the button writes; absent when nothing changes or it must not. */
    new?: string;
    /** Why the record cannot be completed. */
    problem?: string;
    /** The terms this server needs in the record. */
    needs?: string;
    /** This server's addresses the record does not name. */
    missing?: string[];
    /** DMARC: the policy there is, and the record for each one to choose. */
    policy?: string;
    choices?: Record<string, string>;
}

type DMARCPolicy = 'none' | 'quarantine' | 'reject';
const dmarcPolicies: DMARCPolicy[] = ['none', 'quarantine', 'reject'];

interface AuthStatus {
    domain: string;
    zone_exists: boolean;
    dns_management_mode?: 'local' | 'external' | 'existing';
    required_records?: { name: string; type: string; content: string; ttl: number; prio?: number }[];
    spf: AuthRecord;
    dkim: AuthRecord;
    dmarc: AuthRecord;
    dkim_selector: string;
    signing_installed: boolean;
    /** The key is in CelikPanel's OpenDKIM signing table. */
    dkim_signed?: boolean;
    /** A different DKIM record at this name is in the zone; it was kept. */
    dkim_owner_record?: boolean;
    /** The automatic DKIM work while it is not finished (30 Oct 2026). */
    automatic?: AutomaticDKIM;
}

// What the automatic DKIM setup of this domain is doing or why it stopped.
// The server sets it; a read of this card never starts it.
// Bu alan adının otomatik DKIM kurulumunun durumu; okuma onu başlatmaz.
interface AutomaticDKIM {
    state: 'pending' | 'waiting' | 'blocked' | 'failed' | 'unknown';
    reason?: string;
    error_line?: string;
}

const automaticStates = ['pending', 'waiting', 'blocked', 'failed', 'unknown'];

// One sentence per state and reason, each naming who acts and how work
// resumes (D-024). A reason this screen does not know falls back to its
// state's sentence.
// Her durum ve neden için kimin ne yapacağını ve işin nasıl süreceğini
// söyleyen tek cümle.
function automaticText(auto: AutomaticDKIM): TranslationKey {
    switch (auto.state) {
    case 'pending': return 'mailauth.auto.pending';
    case 'waiting': return 'mailauth.auto.waiting';
    case 'unknown': return auto.reason === 'stale' ? 'mailauth.auto.stale' : 'mailauth.auto.unknown';
    case 'blocked': return 'mailauth.auto.dnsNotReady';
    default:
        if (auto.reason === 'key_failed') return 'mailauth.auto.keyFailed';
        if (auto.reason === 'dns_publish_failed') return 'mailauth.auto.dnsFailed';
        return 'mailauth.auto.signingFailed';
    }
}

interface MailAuthPanelProps {
    domainId: number;
    readOnly?: boolean;
}

// Mail authentication (roadmap 3C): one card per record. The status is
// derived server-side from the zone AND a live DNS lookup, so "verified"
// means the world can actually see it — never an assumption.
//
// E-posta kimlik doğrulaması (yol haritası 3C): kayıt başına bir kart. Durum,
// sunucu tarafında zone'dan VE canlı DNS sorgusundan türetilir; "doğrulandı"
// demek dünyanın onu gerçekten görebildiği demektir — asla varsayım değil.
const recordStates = ['ok', 'served', 'pending', 'missing', 'no_key', 'incomplete', 'review'];

function authRecord(value: unknown): AuthRecord {
    if (!value || typeof value !== 'object') throw new Error('record');
    const record = value as Record<string, unknown>;
    // A state this screen does not know is not "Missing".
    // Bu ekranın bilmediği durum "Eksik" değildir.
    if (typeof record.status !== 'string' || !recordStates.includes(record.status)) throw new Error('status');
    if (typeof record.recommended !== 'string' || typeof record.resolved !== 'boolean') throw new Error('field');
    return value as AuthRecord;
}

// What the server found for the three records, in its zone and in live DNS.
// Sunucunun üç kayıt için kendi bölgesinde ve canlı DNS'te bulduğu.
function decodeAuthStatus(raw: unknown): AuthStatus {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    const body = raw as Record<string, unknown>;
    if (typeof body.signing_installed !== 'boolean') throw new Error('field');
    if (body.automatic !== undefined) {
        const auto = body.automatic as Record<string, unknown> | null;
        if (!auto || typeof auto !== 'object' || typeof auto.state !== 'string' || !automaticStates.includes(auto.state)) throw new Error('automatic');
    }
    authRecord(body.spf);
    authRecord(body.dkim);
    authRecord(body.dmarc);
    return raw as AuthStatus;
}

export function MailAuthPanel({ domainId, readOnly = false }: MailAuthPanelProps) {
    const { t } = useI18n();
    // alpha.127: signing that fails twice is repaired on the mail setup; the
    // administrator is sent there, everyone else is told their provider acts.
    // İki kez olmayan imzalama posta kurulumunda onarılır.
    const isAdmin = useAuth().role === 'admin';
    const navigate = useNavigate();
    const openMailSetup = () => navigate('/components#mail-stacks');
    const auth = useRemote(`/api/v1/domains/${domainId}/mail/auth`, decodeAuthStatus);
    const answer = useLostAnswer(() => auth.retry());
    const [busy, setBusy] = useState<string | null>(null);
    // The policy chosen here; null: the one the record has.
    const [dmarcPolicy, setDmarcPolicy] = useState<DMARCPolicy | null>(null);
    // A record is published, or a key made, only against the state the server
    // sent and is not being asked about again.
    // Kayıt yalnız sunucunun gönderdiği ve yeniden sorulmayan duruma karşı
    // yayımlanır, anahtar da öyle üretilir.
    const settled = auth.remote.state === 'known' && !auth.reading && !answer.holding;
    // While the automatic setup runs, the card is read again (only read; the
    // server never starts work on a read).
    // Otomatik kurulum sürerken kart yeniden okunur (yalnız okunur).
    const running = auth.remote.state === 'known' &&
        (auth.remote.value.automatic?.state === 'pending' || auth.remote.value.automatic?.state === 'waiting');
    useRefreshEvery(auth, 10_000, running);
    // When the automatic setup ends it has published its records: the zone's
    // record list and the DNS overview read again. A read only.
    // Otomatik kurulum bitince kayıtlarını yayımlamıştır; bölge listesi ve DNS
    // özeti yeniden okunur. Yalnız okur.
    const wasRunning = useRef(false);
    const knownNow = auth.remote.state === 'known';
    useEffect(() => {
        // Only a known answer decides: a failed poll is not the end of the setup.
        if (!knownNow) return;
        if (wasRunning.current && !running) invalidate('mail', 'dns');
        wasRunning.current = running;
    }, [running, knownNow]);

    // "Try again" queues the automatic setup once; while it is pending the
    // server answers that it is already running and starts nothing.
    // "Yeniden dene" otomatik kurulumu bir kez kuyruğa koyar.
    const retryAutomatic = async () => {
        if (readOnly || !settled) return;
        setBusy('dkim-auto');
        try {
            const res = await answer.send(`/api/v1/domains/${domainId}/mail/auth/automatic`, { method: 'POST' });
            if (!res) return;
            if (!res.ok) {
                refuse(await readApiError(res), 'mailauth.autoFailed');
                return;
            }
            setFailure(null); showToast('success', t('mailauth.auto.queued'));
            answer.settle();
            invalidate('mail');
        } finally {
            setBusy(null);
        }
    };

    // A refused change stays above the records until the next one succeeds
    // (owner feedback 2026-10-31).
    const { refusal: failure, setRefusal: setFailure } = useRefusal();
    const refuse = (problem: ApiError, sentence: TranslationKey) => {
        // Said once, in the banner (useRefusal): no notice repeats it.
        setFailure({ problem, sentence });
    };

    const generateKey = async () => {
        if (readOnly || !settled) return;
        setBusy('dkim-key');
        try {
            const res = await answer.send(`/api/v1/domains/${domainId}/mail/auth/dkim`, { method: 'POST' });
            if (!res) return;
            if (!res.ok) {
                refuse(await readApiError(res), 'mailauth.keyFailed');
                return;
            }
            // The key can exist while signing with it could not be switched
            // on; that is said, not hidden behind "key generated".
            // Anahtar varken imzalama açılamamış olabilir; bu gizlenmez.
            const body = await res.json() as { signing?: boolean; signing_error?: string };
            if (body.signing === false) {
                // The signer's own words are technical: under Technical details.
                showToast('warning', t(isAdmin ? 'adminNext.mail.keySigningFailed' : 'mailauth.keySigningFailed'), {
                    ...(body.signing_error ? { details: { label: t('problem.details'), text: body.signing_error } } : {}),
                    ...(isAdmin ? { action: { label: t('adminNext.openMailSetup'), run: openMailSetup } } : {}),
                });
            } else {
                setFailure(null); showToast('success', t('mailauth.keyGenerated'));
            }
            answer.settle();
            invalidate('mail');
        } finally {
            setBusy(null);
        }
    };

    // `value` is the record the card shows: when it is not what would be
    // written any more, the server writes nothing and says so.
    const apply = async (record: 'spf' | 'dkim' | 'dmarc', value: string, changes: boolean, policy?: DMARCPolicy) => {
        if (readOnly || auth.remote.state !== 'known' || !settled || auth.remote.value.dns_management_mode === 'external') return;
        setBusy(record);
        try {
            const body: Record<string, string> = { record, value };
            if (policy) body.dmarc_policy = policy;
            const res = await answer.send(`/api/v1/domains/${domainId}/mail/auth/apply`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body),
            });
            if (!res) return;
            if (!res.ok) {
                // Only the refusals this screen has its own sentence for are
                // named; a remote server's wording is never shown.
                // Yalnız bu ekranın kendi cümlesi olan retler adlandırılır;
                // uzak sunucunun sözü asla gösterilmez.
                let code = '';
                try {
                    code = String(((await res.json()) as { code?: unknown } | null)?.code ?? '');
                } catch {
                    code = '';
                }
                const keys: Record<string, TranslationKey> = { REMOTE_DNS_MAIL_RECORD_CONFLICT: 'mailauth.remoteConflict', REMOTE_DNS_MAIL_ADDRESS_REQUIRED: 'mailauth.remoteAddressRequired', REMOTE_DNS_UNAVAILABLE: 'mailauth.remoteUnavailable',
                    MAIL_RECORD_REVIEW: 'mailauth.refused.review', MAIL_RECORD_CHANGED: 'mailauth.refused.changed', MAIL_RECORD_OWNERS: 'mailauth.refused.owners' };
                // The code stays under Technical details; the remote words are not shown.
                const problem: ApiError = { message: keys[code] ? t(keys[code]) : '', ...(code ? { code } : {}) };
                setFailure({ problem, sentence: 'mailauth.applyFailed' }); // said once, in the banner
                // The record is not the one shown: the card reads it again.
                if (code.startsWith('MAIL_RECORD_')) invalidate('mail', 'dns');
                return;
            }
            setFailure(null);
            setDmarcPolicy(null);
            showToast('success', t(changes ? 'mailauth.updated' : 'mailauth.applied'));
            answer.settle();
            // The records now in the zone: the DNS list and the overview read
            // again as well as the mail status.
            // Bölgedeki kayıtlar: DNS listesi ve özet de yeniden okunur.
            invalidate('mail', 'dns');
        } finally {
            setBusy(null);
        }
    };

    const copy = (value: string) => {
        navigator.clipboard?.writeText(value).then(() => showToast('success', t('mailauth.copied')));
    };

    return (
        <RemoteGate
            remote={auth.remote}
            checking={t('mailauth.checking')}
            failed={t('mailauth.unknown')}
            onRetry={() => void auth.retry()}
            busy={auth.reading}
        >
            {(shown) => (
                <AuthRecords
                    status={shown.value}
                    readOnly={readOnly}
                    canChange={settled && !shown.stale}
                    busy={busy}
                    answer={answer}
                    failure={failure}
                    dmarcPolicy={dmarcPolicy}
                    setDmarcPolicy={setDmarcPolicy}
                    onApply={apply}
                    onGenerateKey={generateKey}
                    onRetryAutomatic={retryAutomatic}
                    onCopy={copy}
                />
            )}
        </RemoteGate>
    );
}

function AuthRecords({
    status,
    readOnly,
    canChange,
    busy,
    answer,
    failure,
    dmarcPolicy,
    setDmarcPolicy,
    onApply: apply,
    onGenerateKey: generateKey,
    onRetryAutomatic: retryAutomatic,
    onCopy: copy,
}: {
    status: AuthStatus;
    readOnly: boolean;
    /** The state on screen is the server's current one, so it may be acted on. */
    canChange: boolean;
    busy: string | null;
    answer: LostAnswerHandle;
    failure: { problem: ApiError; sentence: TranslationKey } | null;
    dmarcPolicy: DMARCPolicy | null;
    setDmarcPolicy: (policy: DMARCPolicy) => void;
    onApply: (record: 'spf' | 'dkim' | 'dmarc', value: string, changes: boolean, policy?: DMARCPolicy) => void;
    onGenerateKey: () => void;
    onRetryAutomatic: () => void;
    onCopy: (value: string) => void;
}) {
    const { t } = useI18n();
    const isAdmin = useAuth().role === 'admin';
    const navigate = useNavigate();
    const openMailSetup = () => navigate('/components#mail-stacks');
    const anyUnresolved = !status.spf.resolved || !status.dmarc.resolved;
    // A record this server's DNS serves while the public lookup could not
    // read its name: the note says why and who acts, instead of "waiting".
    const anyServed = [status.spf, status.dkim, status.dmarc].some(record => record.status === 'served');
    const auto = status.automatic;
    const hasKey = status.dkim.status !== 'no_key';
    const external = status.dns_management_mode === 'external';
    const { spf, dkim, dmarc } = status;
    // Another DKIM record stands at the name: it is the owner's and is kept.
    const ownersDKIM = !!status.dkim_owner_record && dkim.status === 'missing';
    // DMARC: the present policy until another one is chosen; choosing one
    // changes only `p=` of the record there is.
    const presentPolicy = dmarcPolicies.find(policy => policy === dmarc.policy) ?? 'none';
    const policy = dmarcPolicy ?? presentPolicy;
    const dmarcValue = dmarc.choices?.[policy] ?? dmarc.recommended;
    const policyChanges = !!dmarc.current?.length && policy !== presentPolicy && dmarcValue !== dmarc.current[0];
    // The automatic setup stopped: the owner can start it again.
    const stopped = !!auto && auto.state !== 'pending' && auto.state !== 'waiting';
    // A key that is not in the signing table signs nothing (an older key, or
    // one placed by hand); the same automatic setup puts it there.
    const unsigned = !auto && hasKey && status.dkim_signed === false;
    const retryButton = !readOnly && (stopped || unsigned) ? (
        <Button variant="secondary" icon={RefreshCw} onClick={retryAutomatic} disabled={busy === 'dkim-auto' || !canChange}>
            {t('mailauth.auto.retry')}
        </Button>
    ) : null;

    return (
        <div className="space-y-4">
            <p className="text-sm text-fg-muted">{t('mailauth.intro')}</p>
            <ResultUnknown answer={answer} />
            <ErrorBanner error={failure?.problem ?? null} sentence={failure?.sentence} />
            {(status.dns_management_mode === 'external' || status.dns_management_mode === 'existing') && <>
                <Note>{t(status.dns_management_mode === 'external' ? 'mailauth.externalHelp' : 'mailauth.remoteHelp')}</Note>
                {status.required_records && <section className="rounded-xl border border-border p-4"><h3 className="font-semibold">{t('mailauth.deliveryRecords')}</h3><dl className="mt-3 divide-y divide-border">{status.required_records.filter(record => record.type !== 'TXT').map((record, index) => <div key={`${record.type}:${record.name}:${index}`} className="flex flex-wrap items-start justify-between gap-3 py-3 text-sm"><div className="min-w-0"><dt className="break-all font-medium">{record.type} {record.name}</dt><dd className="mt-1 break-all text-fg-muted">{record.prio ? `${record.prio} ` : ''}{record.content}</dd></div><Button variant="secondary" onClick={() => copy(record.content)}>{t('conn.copy')}</Button></div>)}</dl></section>}
            </>}

            {auto && (
                <div className="space-y-2">
                    <Note>{isAdmin && automaticText(auto) === 'mailauth.auto.signingFailed' ? (
                        <>{t('adminNext.mail.autoSigningFailed')}{' '}
                            <button type="button" onClick={openMailSetup} className="font-semibold text-primary underline underline-offset-2 max-sm:min-h-11" data-admin-step="/components#mail-stacks">{t('adminNext.openMailSetup')}</button>
                        </>
                    ) : t(automaticText(auto))}</Note>
                    {stopped && auto.error_line && (
                        <p className="break-all rounded-lg bg-surface-2/60 px-3 py-2 font-mono text-xs text-fg-muted">{auto.error_line}</p>
                    )}
                    {stopped && retryButton}
                </div>
            )}
            {unsigned && (
                <div className="space-y-2">
                    <Note>{t('mailauth.notSigned')}</Note>
                    {retryButton}
                </div>
            )}
            {status.dns_management_mode === 'external' && hasKey && status.dkim.status !== 'ok' && (
                <Note>{t('mailauth.externalDKIM')}</Note>
            )}
            {!status.signing_installed && status.dkim.status !== 'no_key' && (
                <Note>{t('mailauth.signingMissing')}</Note>
            )}
            {anyServed ? <Note>{t('mailauth.servedNote')}</Note> : anyUnresolved && <Note>{t('mailauth.unresolvedNote')}</Note>}

            <RecordCard
                icon={ShieldCheck}
                title="SPF"
                descKey="mailauth.spfDesc"
                record={spf}
                next={spf.status === 'missing' ? spf.recommended : spf.new}
                note={spf.status === 'incomplete' ? (
                    <>{t('mailauth.spf.incomplete', { ips: (spf.missing ?? []).join(', ') })}{' '}{t(external ? 'mailauth.spf.incompleteElsewhere' : 'mailauth.spf.incompleteHere')}</>
                ) : spf.status === 'review' ? t(spfProblemText(spf.problem), { name: spf.name, ips: (spf.missing ?? []).join(', ') }) : null}
                busy={busy === 'spf' || !canChange}
                readOnly={readOnly || external}
                onApply={(value, changes) => apply('spf', value, changes)}
                onCopy={copy}
            />

            <RecordCard
                icon={KeyRound}
                title="DKIM"
                descKey="mailauth.dkimDesc"
                record={ownersDKIM ? { ...dkim, status: 'review', current: dkim.zone_value ? [dkim.zone_value] : [], needs: dkim.recommended } : dkim}
                next={dkim.recommended}
                note={status.dkim_owner_record ? t('mailauth.ownerRecord', { name: dkim.name }) : null}
                busy={busy === 'dkim' || !canChange}
                readOnly={readOnly || external}
                onApply={(value, changes) => apply('dkim', value, changes)}
                onCopy={copy}
                extraAction={
                    !readOnly && dkim.status === 'no_key' && !auto ? (
                        <Button variant="primary" icon={KeyRound} onClick={generateKey} disabled={busy === 'dkim-key' || !canChange}>
                            {t('mailauth.generateKey')}
                        </Button>
                    ) : undefined
                }
            />

            <RecordCard
                icon={FileCheck2}
                title="DMARC"
                descKey="mailauth.dmarcDesc"
                record={dmarc.problem ? { ...dmarc, status: 'review' } : dmarc}
                next={dmarc.status === 'missing' || dmarc.status === 'pending' || policyChanges ? dmarcValue : undefined}
                note={dmarc.problem ? t(dmarc.problem === 'several' ? 'mailauth.dmarc.several' : 'mailauth.dmarc.unreadable', { name: dmarc.name })
                    : policyChanges ? t('mailauth.dmarc.keeps') : null}
                busy={busy === 'dmarc' || !canChange}
                readOnly={readOnly || external}
                onApply={(value, changes) => apply('dmarc', value, changes, policy)}
                onCopy={copy}
                extraControls={!readOnly && !external && !dmarc.problem ? (
                    <label className="flex flex-wrap items-center gap-2 text-sm text-fg-muted">
                        {t('mailauth.dmarcPolicy')}
                        <select
                            value={policy}
                            onChange={(e) => setDmarcPolicy(e.target.value as DMARCPolicy)}
                            className={`${inputClass} field-md max-w-full`}
                        >
                            <option value="none">{t('mailauth.policy.none')}</option>
                            <option value="quarantine">{t('mailauth.policy.quarantine')}</option>
                            <option value="reject">{t('mailauth.policy.reject')}</option>
                        </select>
                    </label>
                ) : undefined}
            />
        </div>
    );
}

function statusTone(status: AuthRecord['status']): { ok: boolean; labelKey: TranslationKey; cls: string } {
    switch (status) {
        case 'ok':
            return { ok: true, labelKey: 'mailauth.status.ok', cls: 'text-success' };
        case 'served':
            return { ok: true, labelKey: 'mailauth.status.served', cls: 'text-success' };
        case 'pending':
            return { ok: false, labelKey: 'mailauth.status.pending', cls: 'text-warning' };
        case 'no_key':
            return { ok: false, labelKey: 'mailauth.status.no_key', cls: 'text-fg-subtle' };
        case 'incomplete':
            return { ok: false, labelKey: 'mailauth.status.incomplete', cls: 'text-warning' };
        case 'review':
            return { ok: false, labelKey: 'mailauth.status.review', cls: 'text-warning' };
        default:
            return { ok: false, labelKey: 'mailauth.status.missing', cls: 'text-fg-subtle' };
    }
}

function RecordCard({
    icon: Icon,
    title,
    descKey,
    record,
    next,
    note,
    busy,
    readOnly,
    onApply,
    onCopy,
    extraAction,
    extraControls,
}: {
    icon: LucideIcon;
    title: string;
    descKey: TranslationKey;
    record: AuthRecord;
    /** What the button writes. */
    next?: string;
    /** Why something has to change or cannot be changed here, and who acts. */
    note?: React.ReactNode;
    busy: boolean;
    readOnly: boolean;
    /** changes: a record that is there gets a new value. */
    onApply: (value: string, changes: boolean) => void;
    onCopy: (v: string) => void;
    extraAction?: React.ReactNode;
    extraControls?: React.ReactNode;
}) {
    const { t } = useI18n();
    const tone = statusTone(record.status);
    const current = record.current ?? [];
    const review = record.status === 'review';
    // The record that is there gets a new value: both are shown before the press.
    const changes = !review && current.length > 0 && !!next && next !== current[0];
    const offered = record.status === 'missing' || record.status === 'pending';
    const values: { label?: TranslationKey; text: string }[] = review
        ? [...current.map(text => ({ label: 'mailauth.value.now' as TranslationKey, text })), ...(record.needs ? [{ label: 'mailauth.value.needs' as TranslationKey, text: record.needs }] : [])]
        : changes ? [{ label: 'mailauth.value.now', text: current[0] }, { label: 'mailauth.value.new', text: next }]
            : [{ text: (record.status === 'missing' ? next : current[0]) || record.recommended }];

    return (
        <div className="rounded-xl border border-border bg-surface p-5" data-mail-record={title}>
            <div className="mb-3 flex flex-wrap items-center gap-3">
                <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/10 text-primary">
                    <Icon className="h-5 w-5" />
                </span>
                <div className="min-w-0 flex-[1_1_12rem]">
                    <h3 className="text-sm font-semibold text-fg">{title}</h3>
                    <p className="text-xs text-fg-muted">{t(descKey)}</p>
                </div>
                <span className={`inline-flex items-center gap-1.5 text-sm font-medium ${tone.cls}`}>
                    <StatusDot ok={tone.ok} />
                    {t(tone.labelKey)}
                </span>
            </div>

            {note && <p className="mb-3 max-w-[75ch] text-sm text-fg [overflow-wrap:anywhere]" role="status">{note}</p>}

            {values.some(value => value.text !== '') && (
                <div className="mb-3 space-y-2">
                    <div className="flex flex-wrap items-center gap-2 text-xs text-fg-subtle">
                        <span>{t('mailauth.recordName')}:</span>
                        <code className="break-all rounded bg-surface-2 px-1.5 py-0.5 font-mono text-fg-muted">{record.name}</code>
                        <span className="rounded bg-surface-2 px-1.5 py-0.5 font-mono text-fg-muted">TXT</span>
                    </div>
                    {values.map((value, index) => (
                        <div key={index}>
                            {value.label && <p className="mb-1 text-xs font-medium text-fg-muted">{t(value.label)}</p>}
                            <div className="flex items-start gap-2">
                                <p className="min-w-0 flex-1 break-all rounded-lg border border-border bg-surface-2/60 px-3 py-2 font-mono text-xs text-fg-muted">
                                    {value.text}
                                </p>
                                <button
                                    onClick={() => onCopy(value.text)}
                                    title={t('mailauth.copy')}
                                    className="mt-0.5 rounded-md p-2 text-fg-muted hover:bg-surface-2 hover:text-fg"
                                >
                                    <Copy className="h-4 w-4" />
                                </button>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>{extraControls}</div>
                <div className="flex items-center gap-2">
                    {extraAction}
                    {!readOnly && (changes || offered) && (
                        <Button variant="primary" icon={changes ? RefreshCw : Plus} onClick={() => onApply(next || current[0] || record.recommended, changes)} disabled={busy}>
                            {t(changes ? 'mailauth.update' : 'mailauth.apply')}
                        </Button>
                    )}
                </div>
            </div>
        </div>
    );
}

function Note({ children }: { children: React.ReactNode }) {
    return (
        <p className="flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
            <Info className="mt-0.5 h-3.5 w-3.5 shrink-0 text-warning" />
            {children}
        </p>
    );
}
