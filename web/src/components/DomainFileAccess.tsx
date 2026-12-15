import { useRef, useState, type ReactNode } from 'react';
import { Download, KeyRound, Plug, ShieldCheck, Trash2 } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { useNavigate } from '../router';
import type { TranslationKey } from '../i18n/en';
import { Button, RemoteGate, ResultUnknown, StatusDot, inputClass } from './ui';
import { apiErrorText, readApiError } from '../lib/apiError';
import { decodeList, useRemote } from '../lib/remote';
import { useLostAnswer } from '../lib/lostAnswer';
import { PasswordInput } from './PasswordInput';
import { passwordAcceptable } from '../lib/passwordPolicy';
import { confirmAction, followOperation, type OperationEnd, type OperationStep } from '../lib/confirmAction';
import { ConnectionDetails, type ConnectionRow } from './ConnectionDetails';
import { fileChangeSentence, withNewPassword, type FileAccessChange } from '../lib/fileAccessChanges';

// The site's file access (alpha.117): FTP over TLS, SFTP and, when the plan
// gives the command line, a jailed SSH. The account is the site's own system
// account, so uploaded files keep the owner the site runs as. The server's
// own OpenSSH and vsftpd do the work, so access keeps working without
// CelikPanel. Since 5 Dec 2026 (owner: "bağlantı bilgileri karmakarışık")
// the connection details come first, in one block, also while access is
// closed; then the problems, then the form that only changes things, then
// the program's steps.
//
// Sitenin dosya erişimi: TLS'li FTP, SFTP ve plan izin verirse hapsedilmiş
// SSH. Önce tek kutuda bağlantı bilgileri, sonra sorunlar, sonra ayar, en
// sonda programın adımları.

interface AccessKey {
    type: string;
    fingerprint: string;
    comment: string;
}

interface AccessView {
    domain: string;
    available: boolean;
    subscriptionStatus: string;
    rights: { fileAccess: boolean; ssh: boolean };
    connection: {
        ftpHost: string;
        sftpHost: string;
        serverIP: string;
        ftpPort: number;
        sftpPort: number;
        username: string;
        startDir: string;
        passiveMin: number;
        passiveMax: number;
    };
    stateError: string;
    /** alpha.127: the subscription's account, named only to whoever manages it. */
    owner: string;
    account: null | {
        enabled: boolean;
        ssh: boolean;
        password: string;
        exists: boolean;
        homeMatches: boolean;
        keysFile: string;
        keys: AccessKey[];
        /** 13 Dec 2026: view, or view_detached when the site's folder is not attached. */
        layout: string;
        /** 14 Dec 2026: sign_in or command_line while that closing is not finished on the server. */
        closing: string;
        /** 15 Dec 2026: the reason of the last change the server refused while it was being made (the administrator's only). */
        lastRefused: string;
    };
    server: null | {
        sshdPresent: boolean;
        sshDropIn: string;
        passwordAuthentication: string;
        ftpInstalled: boolean;
        ftpConfig: string;
        ftpCertificate: string;
        ftpCertificateSHA256: string;
        fail2banInstalled: boolean;
        siteUsersWithShell: number;
        // alpha.118: the command line's tools this server lacks (read only).
        jailMissing: string[];
        jailPackages: string[];
        jailUnknown: string[];
    };
}

const str = (value: unknown): string => (typeof value === 'string' ? value : '');
const num = (value: unknown): number => (typeof value === 'number' ? value : 0);
// The values of a change's sentence: text only.
const decodeVars = (value: unknown): Record<string, string> => Object.fromEntries(
    Object.entries(value && typeof value === 'object' ? value as Record<string, unknown> : {}).filter(([, v]) => typeof v === 'string'),
) as Record<string, string>;

function decodeAccess(raw: unknown): AccessView {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    const body = raw as Record<string, unknown>;
    const rights = (body.rights ?? {}) as Record<string, unknown>;
    const connection = (body.connection ?? {}) as Record<string, unknown>;
    if (typeof body.available !== 'boolean' || typeof rights.file_access !== 'boolean') throw new Error('field');
    const state = body.state as Record<string, unknown> | undefined;
    const account = state?.account as Record<string, unknown> | undefined;
    const server = state?.server as Record<string, unknown> | undefined;
    return {
        domain: str(body.domain),
        available: body.available,
        subscriptionStatus: str(body.subscription_status) || 'active',
        rights: { fileAccess: rights.file_access, ssh: rights.ssh === true },
        connection: {
            ftpHost: str(connection.ftp_host),
            sftpHost: str(connection.sftp_host),
            serverIP: str(connection.server_ip),
            ftpPort: num(connection.ftp_port) || 21,
            sftpPort: num(connection.sftp_port) || 22,
            username: str(connection.username),
            startDir: str(connection.start_dir),
            passiveMin: num(connection.passive_min),
            passiveMax: num(connection.passive_max),
        },
        stateError: str(body.state_error),
        owner: str(body.owner),
        account: account ? {
            enabled: account.enabled === true,
            ssh: account.ssh === true,
            password: str(account.password),
            exists: account.exists === true,
            homeMatches: account.home_matches === true,
            keysFile: str(account.keys_file),
            keys: decodeList<Record<string, unknown>>(account.keys ?? []).map((key) => ({
                type: str(key.type), fingerprint: str(key.fingerprint), comment: str(key.comment),
            })),
            layout: str(account.layout),
            closing: str(account.closing),
            lastRefused: str(account.last_refused),
        } : null,
        server: server ? {
            sshdPresent: server.sshd_present === true,
            sshDropIn: str(server.ssh_drop_in),
            passwordAuthentication: str(server.password_authentication),
            ftpInstalled: server.ftp_installed === true,
            ftpConfig: str(server.ftp_config),
            ftpCertificate: str(server.ftp_certificate),
            ftpCertificateSHA256: str(server.ftp_certificate_sha256),
            fail2banInstalled: server.fail2ban_installed === true,
            siteUsersWithShell: num(server.site_users_with_shell),
            jailMissing: decodeList<unknown>(server.jail_missing ?? []).map(str).filter(Boolean),
            jailPackages: decodeList<unknown>(server.jail_packages ?? []).map(str).filter(Boolean),
            jailUnknown: decodeList<unknown>(server.jail_unknown ?? []).map(str).filter(Boolean),
        } : null,
    };
}

interface Preview {
    refusal: string;
    detail: string;
    changes: FileAccessChange[];
    warnings: string[];
    /** A change that closed new sign-ins but could not end an open session (sessions_open), and which closing applies. */
    incomplete: string;
    incompleteClosed: string;
}

function decodePreview(raw: unknown): Preview {
    const body = (raw ?? {}) as Record<string, unknown>;
    return {
        refusal: str(body.refusal),
        detail: str(body.detail),
        incomplete: str(body.incomplete),
        incompleteClosed: str(body.incomplete_closed),
        changes: decodeList<Record<string, unknown>>(body.changes ?? []).map((change) => ({
            kind: str(change.kind), target: str(change.target), action: str(change.action), detail: str(change.detail),
            say: str(change.say), vars: decodeVars(change.vars),
        })),
        warnings: decodeList<unknown>(body.warnings ?? []).map(str).filter(Boolean),
    };
}

// Warnings the page already shows as a standing note are not repeated.
const SHOWN_ON_PAGE = new Set(['ftp_not_installed', 'ftp_owner_config', 'ftp_self_signed', 'fail2ban_missing', 'ssh_password_auth_off']);
const MISSING_PREFIX = 'not on this server: ';
// The Agent's reason for a folder larger than one pass removes (cmd/agent/tree_walk_linux.go errTreeWalkBounds).
const WALK_BOUNDS = 'the folder holds more entries than one walk goes through';
// A change's own sentence of a closing not finished: the page's standing note
// of the same closing is not said beside it (one sentence at a time, F15).
const CLOSING_SAID = ['.incomplete.', 'fileAccess.warn.root_left', 'adminNext.access.rootLeft'];

function changeWarnings(answered: Preview, t: (key: TranslationKey) => string, isAdmin: boolean): Array<{ key: TranslationKey; vars?: Record<string, string> }> {
    const out: Array<{ key: TranslationKey; vars?: Record<string, string> }> = [];
    for (const warning of answered.warnings) {
        if (SHOWN_ON_PAGE.has(warning)) continue;
        if (warning === 'jail_programs_missing') {
            // The Panel names the programs in the change's values (every
            // caller); the Agent's own detail reaches the administrator only.
            const note = answered.changes.find((c) => c.kind === 'jail' && (c.say === 'jailMissing' || c.detail.startsWith(MISSING_PREFIX)));
            const names = note ? (note.vars?.names ?? note.detail.slice(MISSING_PREFIX.length)).trim() : '';
            if (names) {
                out.push({ key: isAdmin ? 'adminNext.access.jailProgramsNamed' : 'fileAccess.warn.jail_programs_missing_named', vars: { names } });
                continue;
            }
        }
        if (warning === 'root_left' && isAdmin) {
            // The administrator reads which folder and which account; the
            // change list's kept line names the folder (access/<account>).
            // Its detail is the Agent's reason: a folder larger than one pass
            // removes needs only saving again (alpha.169 lab, F15).
            const kept = answered.changes.find((c) => c.kind === 'view' && c.action === 'keep');
            const folder = kept?.target ?? '';
            const account = folder.split('/').filter(Boolean).pop() ?? '';
            if (folder && account) {
                const large = (kept?.detail ?? '').includes(WALK_BOUNDS);
                out.push({ key: large ? 'adminNext.access.rootLeftLarge' : 'adminNext.access.rootLeft', vars: { folder, account } });
                continue;
            }
        }
        const key = `fileAccess.warn.${warning}` as TranslationKey;
        if (t(key) !== key) out.push({ key });
    }
    return out;
}

function Notice({ tone, children }: { tone: 'warning' | 'danger' | 'info'; children: ReactNode }) {
    const colors = tone === 'danger'
        ? 'border-danger/40 bg-danger/10'
        : tone === 'warning' ? 'border-warning/40 bg-warning/10' : 'border-border bg-surface-2';
    return <p className={`rounded-lg border px-3 py-2 text-sm text-fg ${colors}`}>{children}</p>;
}

// Whether FTP is a way to connect here: one answer, from the server's own
// read (the same field the FTP-missing notice is decided from), for the
// details block, the steps and the passive-ports note. Unknown while the
// server's state is not read.
// FTP burada bağlanma yolu mu: tek kaynak, sunucunun okunan durumu.
function ftpState(view: AccessView): 'usable' | 'missing' | 'unknown' {
    if (!view.server) return 'unknown';
    return view.server.ftpInstalled ? 'usable' : 'missing';
}

// A locked password is the account's own password while access is closed;
// opening access again unlocks it, so it counts as set.
// Kilitli parola, erişim kapalıyken hesabın parolasıdır; erişim açılınca çözülür.
const hasPassword = (account: NonNullable<AccessView['account']>) => account.password === 'set' || account.password === 'locked';

export function DomainFileAccess({ domainId, isAdmin = false }: { domainId: number; domainName: string; isAdmin?: boolean }) {
    const { t } = useI18n();
    const navigate = useNavigate();
    const url = `/api/v1/domains/${domainId}/access`;
    const access = useRemote(url, decodeAccess);
    const answer = useLostAnswer(() => access.retry());
    const [enabled, setEnabled] = useState<boolean | null>(null);
    const [ssh, setSSH] = useState<boolean | null>(null);
    const [password, setPassword] = useState('');
    const [newKey, setNewKey] = useState('');
    const [removeKeys, setRemoveKeys] = useState<string[]>([]);
    const [preview, setPreview] = useState<Preview | null>(null);
    const [busy, setBusy] = useState(false);
    const [problem, setProblem] = useState('');
    const [toolsProblem, setToolsProblem] = useState('');
    // What the last saved change reported and the page does not already
    // show: kept beside the form, not as pop-ups over the page.
    const [lastWarnings, setLastWarnings] = useState<Array<{ key: TranslationKey; vars?: Record<string, string> }>>([]);
    // The details block at the top: after access is opened from the form
    // below, the page brings it back into view when it was scrolled past.
    const detailsRef = useRef<HTMLDivElement | null>(null);

    const reset = () => {
        setEnabled(null);
        setSSH(null);
        setPassword('');
        setNewKey('');
        setRemoveKeys([]);
        setPreview(null);
        setProblem('');
    };

    return (
        <RemoteGate
            remote={access.remote}
            checking={t('fileAccess.checking')}
            failed={t('fileAccess.unknown')}
            onRetry={() => void access.retry()}
            busy={access.reading}
        >
            {(shown) => {
                const view = shown.value;
                const settled = access.remote.state === 'known' && !access.reading && !answer.holding && !shown.stale;
                const current = view.account;
                // The details are shown whenever the site has files and its
                // connection was read: while access is closed, and to a
                // reader who cannot change it.
                const showDetails = view.available && view.connection.username !== '';
                const wantEnabled = enabled ?? current?.enabled ?? false;
                const wantSSH = wantEnabled && (ssh ?? current?.ssh ?? false);
                const body = {
                    enabled: wantEnabled,
                    ssh: wantSSH,
                    password: wantEnabled ? password : '',
                    add_keys: wantEnabled && newKey.trim() ? [newKey.trim()] : [],
                    remove_keys: removeKeys,
                };
                const dirty = current !== null && (wantEnabled !== current.enabled || wantSSH !== current.ssh
                    || body.password !== '' || body.add_keys.length > 0 || removeKeys.length > 0);
                // Whether this reader may change the access at all (the
                // controls are still off while a read or a change runs).
                const mayChange = current !== null && view.subscriptionStatus === 'active' && view.rights.fileAccess;
                // A closing that is not finished on the server is finished by
                // saving the same setting again.
                const savable = dirty || (current !== null && current.closing !== '');
                const canChange = settled && !busy && mayChange;
                // A typed password must meet the rule; the field names what
                // is still needed and the review stays off until then.
                const passwordWeak = body.password !== '' && !passwordAcceptable(body.password, 'file_access');

                const send = async (method: 'POST' | 'PUT') => {
                    if (passwordWeak) return;
                    setProblem('');
                    setBusy(true);
                    const exchange = async () => {
                        const target = method === 'POST' ? `${url}/preview` : url;
                        const init = { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
                        // A preview only reads: when its answer is lost, the
                        // person is told and nothing is repeated. A change goes
                        // through the lost-answer guard (D-024).
                        let res: Response | null;
                        if (method === 'POST') {
                            try {
                                res = await fetch(target, init);
                            } catch {
                                setProblem(t('fileAccess.previewUnknown'));
                                return;
                            }
                        } else {
                            res = await answer.send(target, init);
                        }
                        if (!res) return;
                        if (!res.ok) {
                            const error = await readApiError(res);
                            if (error.code === 'FILE_ACCESS_SSH_TOOLS_MISSING') {
                                // The server lacks the command line's tools: the
                                // notice beside the option says who acts.
                                setProblem(t('fileAccess.sshTools.missing', { names: (error.details ?? []).join(', ') }));
                                setSSH(null);
                                await access.retry();
                            } else if (error.code === 'FILE_ACCESS_REFUSED' && VIEW_REFUSALS.has(error.reason ?? '')) {
                                // The account's own root could not be made, so
                                // nothing was opened. The administrator reads the
                                // cause and the fix; a customer or a reseller
                                // reads that the provider puts it right, without
                                // a path, a unit or a number (the same in the
                                // review below).
                                setProblem(isAdmin ? viewRefusalForAdmin(error.reason ?? '', error.message ?? '', view.connection.username, t) : t('conndet.viewRefused'));
                            } else if (error.code === 'FILE_ACCESS_REFUSED' && !isAdmin) {
                                // A customer or a reseller never reads the server's
                                // own words: they name server folders and units.
                                setProblem(refusalForCustomer(error.reason ?? '', t));
                            } else {
                                setProblem(error.message && error.code === 'FILE_ACCESS_REFUSED'
                                    ? `${apiErrorText(error, t)} ${error.message}` : apiErrorText(error, t));
                            }
                            setPreview(null);
                            return;
                        }
                        let raw: unknown;
                        try {
                            raw = await res.json();
                        } catch {
                            if (method === 'PUT') answer.lose();
                            else setProblem(t('fileAccess.previewUnknown'));
                            return;
                        }
                        const answered = decodePreview(raw);
                        if (method === 'POST') {
                            setPreview(answered);
                            return;
                        }
                        answer.settle();
                        if (answered.incomplete) {
                            // New sign-ins are closed, an open session is not
                            // ended yet: neither "saved" nor "closed"; said on
                            // the page, first.
                            setLastWarnings([{ key: incompleteKey(answered.incompleteClosed, isAdmin), vars: { account: view.connection.username } },
                                ...changeWarnings(answered, t, isAdmin)]);
                        } else {
                            setLastWarnings(changeWarnings(answered, t, isAdmin));
                            showToast('success', t(wantEnabled ? 'fileAccess.saved' : 'fileAccess.closed'));
                        }
                        reset();
                        await access.retry();
                        const details = detailsRef.current;
                        if (wantEnabled && details && typeof details.getBoundingClientRect === 'function' && details.getBoundingClientRect().top < 0) {
                            details.scrollIntoView({ behavior: 'smooth', block: 'start' });
                        }
                    };
                    // alpha.169 lab (F15): a change runs in the panel's own
                    // locked progress window until the access is read again,
                    // so the page never says "Access is open." while a closing
                    // is being applied. A review only reads, on the page.
                    try {
                        if (method === 'POST') await exchange();
                        else {
                            await followOperation({
                                progressTitle: t('fileAccess.applying'),
                                action: async (report) => {
                                    report.steps([{ id: 'apply', label: t('fileAccess.applyingStep'), state: 'running', since: Date.now() }]);
                                    await exchange();
                                },
                            });
                        }
                    } finally {
                        setBusy(false);
                    }
                };

                // alpha.118: what the command line needs is installed before it
                // is turned on. The administrator installs exactly the packages
                // shown; a lost answer reads the server again (D-024).
                const tools = view.server?.jailMissing ?? [];
                const sshBlocked = view.rights.ssh && tools.length > 0 && !current?.ssh;
                // alpha.127 (owner's order of 6 Nov): installing runs on the
                // server, so it is asked in the panel's own window and then
                // shown there, locked, step by step, until it ends; the
                // option appears without a reload because the access state is
                // read again before the window says it is done.
                // Kurulum panelin kendi penceresinde sorulur ve adım adım,
                // kilitli gösterilir; seçenek sayfa yenilenmeden görünür.
                const installTools = async () => {
                    const packages = view.server?.jailPackages ?? [];
                    if (packages.length === 0 || busy) return;
                    const names = packages.join(', ');
                    setToolsProblem('');
                    await confirmAction({
                        title: t('adminNext.access.confirmTitle', { packages: names }),
                        message: t('adminNext.access.confirmMessage', { packages: names }),
                        confirmLabel: t('fileAccess.sshTools.install'),
                        progressTitle: t('adminNext.access.progressTitle', { packages: names }),
                        action: async (report): Promise<OperationEnd> => {
                            const installing: OperationStep = { id: 'install', label: t('adminNext.access.stepInstall', { packages: names }), state: 'running', since: Date.now() };
                            const checking: OperationStep = { id: 'check', label: t('adminNext.access.stepCheck'), state: 'pending' };
                            report.steps([installing, checking]);
                            setBusy(true);
                            try {
                                const res = await answer.send('/api/v1/service/file-access-tools', {
                                    method: 'POST', headers: { 'Content-Type': 'application/json' },
                                    body: JSON.stringify({ packages }),
                                });
                                // No answer: the guard reads the server again; nothing is sent twice.
                                if (!res) return { state: 'unknown', reason: t('common.resultUnknown') };
                                if (!res.ok) {
                                    const error = await readApiError(res);
                                    const reason = error.code === 'FILE_ACCESS_TOOLS_CHANGED' ? t('fileAccess.sshTools.changed')
                                        : error.code === 'FILE_ACCESS_TOOLS_FAILED' ? t('fileAccess.sshTools.failed', { reason: error.message })
                                            : error.code === 'FILE_ACCESS_TOOLS_UNSUPPORTED' ? error.message : apiErrorText(error, t);
                                    setToolsProblem(reason);
                                    report.steps([{ ...installing, state: 'failed' }, checking]);
                                    await access.retry();
                                    return { state: error.code === 'FILE_ACCESS_TOOLS_CHANGED' ? 'blocked' : 'failed', reason };
                                }
                                answer.settle();
                                report.steps([{ ...installing, state: 'done' }, { ...checking, state: 'running', since: Date.now() }]);
                                await access.retry();
                                report.steps([{ ...installing, state: 'done' }, { ...checking, state: 'done' }]);
                                return { state: 'done', message: t('fileAccess.sshTools.installed') };
                            } finally {
                                setBusy(false);
                            }
                        },
                    });
                };

                return (
                    <div className="space-y-5">
                        <div>
                            <div className="flex items-center gap-2">
                                <Plug className="h-5 w-5 text-fg-subtle" aria-hidden="true" />
                                <h3 className="text-base font-semibold text-fg">{t('fileAccess.title')}</h3>
                            </div>
                            <p className="mt-1 text-sm text-fg-muted">{t('fileAccess.desc')}</p>
                        </div>
                        {showDetails && <div ref={detailsRef}><AccessDetails view={view} mayChange={mayChange} /></div>}
                        <ResultUnknown answer={answer} />
                        <AccessBlockers view={view} isAdmin={isAdmin} detailsShown={showDetails} closingSaid={lastWarnings.some((w) => CLOSING_SAID.some((said) => w.key.includes(said)))} />
                        {lastWarnings.length > 0 && (
                            <div className="space-y-2">
                                {lastWarnings.map((w) => <Notice key={w.key} tone="warning">{t(w.key, w.vars)}</Notice>)}
                            </div>
                        )}

                        {current && view.available && (
                            <div className="rounded-xl border border-border bg-surface p-4 space-y-4">
                                <label className="flex items-start gap-3">
                                    <input
                                        type="checkbox"
                                        className="mt-0.5 h-4 w-4 accent-primary"
                                        checked={wantEnabled}
                                        disabled={!canChange && !(current.enabled && settled)}
                                        onChange={(e) => { setEnabled(e.target.checked); setPreview(null); }}
                                    />
                                    <span>
                                        <span className="block text-sm font-medium text-fg">{t('fileAccess.enable')}</span>
                                        <span className="block text-xs text-fg-subtle">{t('fileAccess.enableHint')}</span>
                                    </span>
                                </label>
                                {/* Closed access with no password yet: the password's
                                    place is shown, off, saying it opens with the tick
                                    above (13 Dec 2026: the details said "Set one below"
                                    while no field was below). */}
                                {!wantEnabled && mayChange && !current.enabled && !hasPassword(current) && (
                                    <label className="block space-y-1 text-sm font-medium text-fg-subtle" data-password-place="">
                                        <span>{t('conndet.passwordFor', { username: view.connection.username })}</span>
                                        <PasswordInput field="file_access" value="" maxLength={128} disabled onChange={() => undefined} />
                                        <span className="block text-xs font-normal text-fg-muted">{t('fileAccess.passwordAfterTick')}</span>
                                    </label>
                                )}
                                {wantEnabled && (
                                    <>
                                        {!sshBlocked && <label className="flex items-start gap-3">
                                            <input
                                                type="checkbox"
                                                className="mt-0.5 h-4 w-4 accent-primary"
                                                checked={wantSSH}
                                                disabled={!canChange || !view.rights.ssh}
                                                onChange={(e) => { setSSH(e.target.checked); setPreview(null); }}
                                            />
                                            <span>
                                                <span className="block text-sm font-medium text-fg">{t('fileAccess.ssh')}</span>
                                                <span className="block text-xs text-fg-subtle">
                                                    {view.rights.ssh ? t('fileAccess.sshHint') : view.owner ? t('adminNext.access.sshNotInPlan', { name: view.owner }) : t('fileAccess.sshNotInPlan')}
                                                    {!view.rights.ssh && view.rights.fileAccess && view.owner && <>{' '}<button type="button" onClick={() => navigate(`/users?rights=${encodeURIComponent(view.owner)}`)} className="font-semibold text-primary underline underline-offset-2 max-sm:min-h-11" data-manager-link="ssh">{t('adminNext.openRights', { name: view.owner })}</button></>}
                                                </span>
                                            </span>
                                        </label>}
                                        {view.rights.ssh && tools.length > 0 && view.server && (
                                            <SSHToolsNotice
                                                server={view.server}
                                                isAdmin={isAdmin}
                                                kept={current.ssh}
                                                ftp={ftpState(view) !== 'missing'}
                                                busy={busy}
                                                disabled={busy || !settled}
                                                problem={toolsProblem}
                                                onInstall={() => void installTools()}
                                            />
                                        )}
                                        <label className="block space-y-1 text-sm font-medium text-fg">
                                            <span>{t(hasPassword(current) ? 'conndet.newPasswordFor' : 'conndet.passwordFor', { username: view.connection.username })}</span>
                                            <PasswordInput
                                                field="file_access"
                                                value={password}
                                                maxLength={128}
                                                disabled={!canChange}
                                                onChange={(value) => { setPassword(value); setPreview(null); }}
                                            />
                                            {/* One sentence about the password at a time: while
                                                the field holds one, the field's own words speak. */}
                                            {password === '' && (
                                                <span className="block text-xs font-normal text-fg-muted" data-password-state="">
                                                    {t(hasPassword(current) ? 'fileAccess.passwordIsSet' : 'fileAccess.passwordNone')}
                                                </span>
                                            )}
                                        </label>
                                        <div className="space-y-2">
                                            <div className="flex items-center gap-2 text-sm font-medium text-fg">
                                                <KeyRound className="h-4 w-4 text-fg-subtle" aria-hidden="true" />
                                                {t('fileAccess.keys')}
                                            </div>
                                            {current.keys.length === 0 ? (
                                                <p className="text-sm text-fg-subtle">{t('fileAccess.keysNone')}</p>
                                            ) : (
                                                <ul className="space-y-1">
                                                    {current.keys.map((key) => (
                                                        <li key={key.fingerprint} className="flex items-center justify-between gap-2 rounded-lg border border-border px-3 py-2 text-xs">
                                                            <span className={`font-mono break-all ${removeKeys.includes(key.fingerprint) ? 'line-through text-fg-subtle' : 'text-fg'}`}>
                                                                {key.type} {key.fingerprint} {key.comment}
                                                            </span>
                                                            <Button
                                                                icon={Trash2}
                                                                disabled={!canChange}
                                                                aria-label={t('fileAccess.keyRemove')}
                                                                onClick={() => {
                                                                    setRemoveKeys((list) => list.includes(key.fingerprint)
                                                                        ? list.filter((item) => item !== key.fingerprint) : [...list, key.fingerprint]);
                                                                    setPreview(null);
                                                                }}
                                                            >
                                                                {t('fileAccess.keyRemove')}
                                                            </Button>
                                                        </li>
                                                    ))}
                                                </ul>
                                            )}
                                            <textarea
                                                value={newKey}
                                                rows={2}
                                                spellCheck={false}
                                                disabled={!canChange}
                                                placeholder="ssh-ed25519 AAAA… you@laptop"
                                                onChange={(e) => { setNewKey(e.target.value); setPreview(null); }}
                                                className={`${inputClass} font-mono text-xs`}
                                            />
                                            <span className="block text-xs text-fg-muted">{t('fileAccess.keyHint')}</span>
                                        </div>
                                    </>
                                )}
                                {problem && <p role="alert" className="text-sm text-danger">{problem}</p>}
                                {preview && (() => {
                                    // The preview was read without the password: the
                                    // new one the request carries is named here.
                                    const changes = withNewPassword(preview.changes, view.connection.username, body.password !== '');
                                    return (
                                    <div className="rounded-lg border border-border bg-surface-2 p-3 text-sm">
                                        <p className="font-medium text-fg">{t('fileAccess.previewTitle')}</p>
                                        {preview.refusal ? (
                                            <p className="mt-1 text-danger" data-access-refusal={preview.refusal}>
                                                {VIEW_REFUSALS.has(preview.refusal)
                                                    ? (isAdmin ? viewRefusalForAdmin(preview.refusal, preview.detail, view.connection.username, t) : t('conndet.viewRefused'))
                                                    : isAdmin ? preview.detail : refusalForCustomer(preview.refusal, t)}
                                            </p>
                                        ) : changes.length === 0 ? (
                                            <p className="mt-1 text-fg-muted">{t('fileAccess.previewNothing')}</p>
                                        ) : (
                                            // Plain sentences; the administrator also reads
                                            // the target (a path, a unit) after each one.
                                            <ul className="mt-1 list-disc space-y-0.5 pl-5 text-fg-muted" data-change-list="">
                                                {changes.map((change, index) => {
                                                    const sentence = fileChangeSentence(change, view.connection.username, wantEnabled);
                                                    return (
                                                        <li key={index} data-change={`${change.kind}/${change.action}`}>
                                                            {t(sentence.key, sentence.vars)}
                                                            {isAdmin && change.target && <>{' '}<span className="break-all font-mono text-xs text-fg-subtle">{change.target}</span></>}
                                                        </li>
                                                    );
                                                })}
                                            </ul>
                                        )}
                                    </div>
                                    );
                                })()}
                                <div className="flex flex-wrap items-center gap-2">
                                    {!preview ? (
                                        <>
                                            <Button variant="primary" icon={ShieldCheck} loading={busy} disabled={!savable || !settled || passwordWeak} onClick={() => void send('POST')}>
                                                {t('fileAccess.review')}
                                            </Button>
                                            {/* Why the button is off, beside it. */}
                                            {!savable && settled && mayChange && (
                                                <span className="text-sm text-fg-muted" data-review-why="">{t('fileAccess.reviewNothing')}</span>
                                            )}
                                        </>
                                    ) : (
                                        <Button variant="primary" icon={ShieldCheck} loading={busy} disabled={!savable || !settled || passwordWeak || preview.refusal !== ''} onClick={() => void send('PUT')}>
                                            {t('fileAccess.apply')}
                                        </Button>
                                    )}
                                    {dirty && <Button disabled={busy} onClick={reset}>{t('fileAccess.cancel')}</Button>}
                                </div>
                            </div>
                        )}

                        {current?.enabled && <AccessRecipe view={view} />}
                    </div>
                );
            }}
        </RemoteGate>
    );
}

// Why the account's own root could not be made (transport
// FileAccessRefusedView*); nothing was opened and nothing was left behind.
const VIEW_REFUSALS = new Set(['view_failed', 'view_group_shared', 'view_unit_owner', 'view_name_invalid']);

// D-053 (14 December 2026): a change that closed new sign-ins but could not
// end an open session. The administrator reads the account and the command;
// everyone else reads that the provider ends it.
function incompleteKey(closed: string, isAdmin: boolean): TranslationKey {
    const which = closed === 'command_line' ? 'command_line' : 'sign_in';
    return `${isAdmin ? 'adminNext.access' : 'fileAccess'}.incomplete.${which}` as TranslationKey;
}

// Refusals whose own sentence already says that the server's administrator
// acts; the others get the sentence that the provider puts it right.
// A site being deleted needs nobody to act.
const REFUSALS_NAMING_WHO_ACTS = new Set(['sshd_include_missing', 'jail_tools_missing', 'sshd_owner_config', 'chroot_unsafe', 'sshd_missing', 'sshd_rejected', 'site_being_deleted']);

// A refusal for a reader who is not the administrator (reviews A-M1, B-S4):
// the screen's sentence and who acts, never the server's own words.
function refusalForCustomer(reason: string, t: (key: TranslationKey, vars?: Record<string, string | number>) => string): string {
    const sentence = apiErrorText({ code: 'FILE_ACCESS_REFUSED', reason, message: '' }, t);
    return REFUSALS_NAMING_WHO_ACTS.has(reason) ? sentence : `${sentence} ${t('conndet.askProvider')}`;
}

// The administrator's sentence: the cause and the fix. Only an unexpected
// failure carries the server's own words, which name host paths.
function viewRefusalForAdmin(reason: string, message: string, username: string, t: (key: TranslationKey, vars?: Record<string, string | number>) => string): string {
    const unit = `celikpanel-files-${username}`;
    if (reason === 'view_group_shared') return t('conndet.viewRefusedAdmin.view_group_shared', { name: username });
    if (reason === 'view_unit_owner') return t('conndet.viewRefusedAdmin.view_unit_owner', { file: `/etc/systemd/system/${unit}.service` });
    if (reason === 'view_name_invalid') return t('conndet.viewRefusedAdmin.view_name_invalid');
    return `${t('conndet.viewRefusedAdmin.view_failed', { unit })} ${message}`.trim();
}

// What stops access, or limits it, comes first: who acts and what they do.
function AccessBlockers({ view, isAdmin, detailsShown, closingSaid = false }: { view: AccessView; isAdmin: boolean; detailsShown: boolean; closingSaid?: boolean }) {
    const { t } = useI18n();
    const navigate = useNavigate();
    // install (alpha.122): the administrator's link to that component's own
    // install dialog in Components; nothing starts until it is confirmed there.
    // Yöneticinin bileşenin kurulum penceresine bağlantısı.
    const notes: Array<{ tone: 'warning' | 'danger' | 'info'; key: TranslationKey; vars?: Record<string, string | number>; text?: string; install?: 'vsftpd' | 'fail2ban'; link?: { to: string; label: TranslationKey } }> = [];
    // alpha.127: whoever manages the subscription (administrator or reseller)
    // opens that account's rights, or resumes it; the account itself is told
    // that its provider acts.
    // Aboneliği yöneten, hesabın haklarını açar ya da sürdürür.
    const owner = view.owner;
    const rights = owner ? { to: `/users?rights=${encodeURIComponent(owner)}`, label: 'adminNext.openRights' as TranslationKey } : undefined;
    if (!view.available) notes.push({ tone: 'info', key: 'fileAccess.block.noSite' });
    else if (!view.rights.fileAccess) notes.push(owner ? { tone: 'warning', key: 'adminNext.access.notInPlan', vars: { name: owner }, link: rights } : { tone: 'warning', key: 'fileAccess.block.notInPlan' });
    if (view.available && view.subscriptionStatus !== 'active') {
        notes.push(owner
            ? { tone: 'danger', key: 'adminNext.access.suspended', vars: { name: owner }, link: { to: `/users?resume=${encodeURIComponent(owner)}`, label: 'adminNext.openAccount' } }
            : { tone: 'danger', key: 'fileAccess.block.suspended' });
    }
    if (view.stateError === 'agent_upgrade_required') notes.push({ tone: 'warning', key: 'fileAccess.block.agentUpgrade' });
    if (view.stateError === 'agent_unavailable') notes.push({ tone: 'warning', key: 'fileAccess.block.agentUnavailable' });
    const account = view.account;
    if (account && !account.exists) notes.push({ tone: 'danger', key: 'fileAccess.block.noAccount' });
    else if (account && !account.homeMatches) notes.push({ tone: 'danger', key: 'fileAccess.block.accountMismatch' });
    // 13 Dec 2026 (docs/FILE-ACCESS-VIEW.md): the site's folder not attached
    // in the account's own root. Only the administrator reads the unit and
    // the command.
    // D-053: a closing that is not finished on the server, read from the
    // server: access is shown neither as open nor as fully closed. Right
    // after the change its own sentence says it already.
    if (!closingSaid && (account?.closing === 'sign_in' || account?.closing === 'command_line')) {
        const which = account.closing === 'sign_in' ? 'closingLeft' : 'commandLineLeft';
        notes.push(isAdmin
            ? { tone: 'danger', key: `adminNext.access.${which}` as TranslationKey, vars: { account: view.connection.username } }
            : { tone: 'danger', key: `fileAccess.${which}` as TranslationKey });
    }
    // Lab fix round (15 Dec 2026, F6): a change the server refused while it
    // was being made is said to the administrator also when the customer
    // pressed; what it had changed was put back.
    if (isAdmin && account?.lastRefused) {
        notes.push({ tone: 'warning', key: 'err.FILE_ACCESS_REFUSED' as TranslationKey, text: apiErrorText({ code: 'FILE_ACCESS_REFUSED', reason: account.lastRefused, message: '' }, t) });
    }
    if (account?.enabled && account.layout === 'view_detached') {
        const unit = `celikpanel-files-${view.connection.username}`;
        notes.push(isAdmin ? { tone: 'danger', key: 'conndet.viewDetachedAdmin', vars: { unit } } : { tone: 'danger', key: 'conndet.viewDetached' });
    }
    const server = view.server;
    if (server) {
        if (!server.sshdPresent) notes.push({ tone: 'danger', key: isAdmin ? 'adminNext.access.noSSHD' : 'fileAccess.block.noSSHD' });
        if (server.sshDropIn === 'owner') notes.push({ tone: 'danger', key: 'fileAccess.block.sshOwner' });
        if (account?.keysFile === 'owner') notes.push({ tone: 'warning', key: 'fileAccess.block.keysOwner' });
        if (server.passwordAuthentication === 'no') notes.push({ tone: 'warning', key: 'fileAccess.block.passwordAuthOff' });
        // A customer reads "FTP: not installed; use SFTP" in the details
        // block, so the notice is not said a second time; the administrator
        // keeps it with its install link.
        if (!server.ftpInstalled) {
            if (isAdmin) notes.push({ tone: 'info', key: 'fileAccess.block.ftpMissingAdmin', install: 'vsftpd' });
            else if (!detailsShown) notes.push({ tone: 'info', key: 'fileAccess.block.ftpMissing' });
        } else if (server.ftpConfig === 'owner') notes.push({ tone: 'info', key: 'fileAccess.block.ftpOwner' });
        if (server.ftpCertificate === 'self_signed') notes.push({ tone: 'info', key: 'fileAccess.block.selfSigned', vars: { sha: server.ftpCertificateSHA256 } });
        if (isAdmin && !server.fail2banInstalled) notes.push({ tone: 'info', key: 'fileAccess.block.fail2ban', install: 'fail2ban' });
        if (isAdmin && server.siteUsersWithShell > 0) notes.push({ tone: 'warning', key: 'fileAccess.block.shells', vars: { count: server.siteUsersWithShell } });
    }
    if (notes.length === 0) return null;
    return (
        <div className="space-y-2">
            {notes.map((note) => (
                <Notice key={note.key} tone={note.tone}>
                    {note.text ?? t(note.key, note.vars)}
                    {note.link && (
                        <>{' '}<button type="button" onClick={() => navigate(note.link!.to)} className="font-semibold text-primary underline underline-offset-2 max-sm:min-h-11" data-manager-link={note.link.to}>
                            {t(note.link.label, { name: owner })}
                        </button></>
                    )}
                    {note.install && (
                        <>{' '}<button type="button" onClick={() => navigate(`/components?component=${note.install}&install=`)} className="font-semibold text-primary underline underline-offset-2 max-sm:min-h-11" data-install-link={note.install}>
                            {t('services.installTitle', { name: t(`services.component.name.${note.install}`) })}
                        </button></>
                    )}
                </Notice>
            ))}
        </div>
    );
}

// alpha.118: in place of the command-line option while the server lacks its
// tools. Says what is missing and who acts; the administrator installs the
// official packages with one press. Everyone else reads one quiet line
// (5 Dec 2026): the command line is not offered yet, file access works, the
// provider can add it; no warning box about what only the administrator can
// do. An account that already has the command line keeps it.
// Komut satırı seçeneğinin yerinde: yöneticiye eksik araçlar ve tek tık;
// diğerlerine tek sakin satır.
function SSHToolsNotice({ server, isAdmin, kept, ftp, busy, disabled, problem, onInstall }: {
    server: NonNullable<AccessView['server']>;
    isAdmin: boolean;
    kept: boolean;
    /** FTP is a way to connect here (not known missing). */
    ftp: boolean;
    busy: boolean;
    disabled: boolean;
    problem: string;
    onInstall: () => void;
}) {
    const { t } = useI18n();
    const names = server.jailMissing.join(', ');
    if (!isAdmin) {
        return (
            <p className="text-sm text-fg-muted" data-ssh-later="">
                {t(ftp ? 'conndet.sshLater' : 'conndet.sshLaterSFTP')}
                {kept && <>{' '}{t('conndet.sshKept')}</>}
            </p>
        );
    }
    return (
        <div role="status" className="space-y-2 rounded-lg border border-warning/40 bg-warning/10 px-3 py-2 text-sm text-fg">
            <p>{t('fileAccess.sshTools.missing', { names })}</p>
            {kept && <p>{t('fileAccess.sshTools.kept')}</p>}
            {server.jailUnknown.length > 0 && <p>{t('adminNext.access.toolsUnknown', { names: server.jailUnknown.join(', ') })}</p>}
            {server.jailPackages.length > 0 && (
                <>
                    <p>{t('fileAccess.sshTools.admin', { packages: server.jailPackages.join(', ') })}</p>
                    <Button variant="primary" icon={Download} loading={busy} disabled={disabled} onClick={onInstall}>
                        {t('fileAccess.sshTools.install')}
                    </Button>
                </>
            )}
            {problem && <p role="alert" className="text-danger">{problem}</p>}
        </div>
    );
}

// The one block of connection details (5 Dec 2026, owner's firm order): the
// user name, the password's state (never a value), SFTP's and FTP's server
// and port, and the start folder, each ready to copy, with the state of the
// access as its first line. Where FTP is not installed, its row says so in
// place of a server and port. The row values are typed into a program, so
// they are monospace.
// Tek bağlantı bilgileri kutusu: kullanıcı adı, parolanın durumu (asla değeri
// değil), SFTP ve FTP sunucusu ve portu, başlangıç klasörü.
function AccessDetails({ view, mayChange }: { view: AccessView; mayChange: boolean }) {
    const { t } = useI18n();
    const c = view.connection;
    const account = view.account;
    const ftp = ftpState(view);
    const server = t('conndet.server');
    const port = t('conndet.port');
    const rows: ConnectionRow[] = [
        { id: 'username', label: t('fileAccess.recipe.username'), values: [{ text: c.username, copyName: t('fileAccess.recipe.username') }] },
    ];
    if (account) {
        // No password yet: where it is set, in the words of the controls
        // below (13 Dec 2026): with access open, the field below; with access
        // closed, the File access tick first; a reader who may not change it
        // is not sent below.
        const none = !mayChange ? 'conndet.passwordNotYet' : account.enabled ? 'conndet.passwordNone' : 'conndet.passwordNoneClosed';
        rows.push({
            id: 'password',
            label: t('conndet.password'),
            words: <>{t(hasPassword(account) ? 'conndet.passwordSet' : none)}{view.server?.passwordAuthentication === 'no' && <>{' '}{t('conndet.keysOnly')}</>}</>,
        });
    }
    rows.push({
        id: 'sftp',
        label: 'SFTP',
        values: [
            { caption: server, text: c.sftpHost, copyName: `SFTP ${server}` },
            { caption: port, text: String(c.sftpPort), copyName: `SFTP ${port}` },
        ],
    });
    if (ftp === 'usable') {
        rows.push({
            id: 'ftp',
            label: t('conndet.ftp'),
            values: [
                { caption: server, text: c.ftpHost, copyName: `FTP ${server}` },
                { caption: port, text: String(c.ftpPort), copyName: `FTP ${port}` },
            ],
        });
    } else if (ftp === 'missing') {
        rows.push({ id: 'ftp', label: t('conndet.ftp'), words: t('conndet.ftpMissing') });
    }
    if (c.startDir) {
        // An account with the command line starts in "/" over SFTP and SSH
        // (and FTP): its own root, where the site's folder is c.startDir
        // beside the command line's folders (the lab's F4, P7 and F11).
        const shell = account?.enabled === true && account.ssh;
        rows.push({
            id: 'folder',
            label: t('conndet.folder'),
            values: [{ text: shell ? '/' : c.startDir, copyName: t('conndet.folder') }],
            hint: shell ? t('conndet.folderShellHint', { folder: c.startDir }) : t('conndet.folderHint'),
        });
    }
    return (
        <ConnectionDetails
            title={t('conndet.title')}
            data-access-details=""
            lead={account && (
                <p className="flex items-center gap-1.5 text-fg" data-access-state={account.enabled ? 'open' : 'closed'}>
                    <StatusDot tone={account.enabled ? 'success' : 'idle'} />
                    <span>{t(account.enabled ? 'conndet.open' : 'conndet.closed')}</span>
                </p>
            )}
            rows={rows}
            footer={c.serverIP ? t('conndet.ipHint', { ip: c.serverIP }) : undefined}
        />
    );
}

// The program's steps (FileZilla's Site Manager). The values themselves are
// in the details block at the top. Where FTP is not a way to connect here,
// the steps are SFTP's only and nothing about FTP is said.
// Programın adımları; değerler en üstteki kutuda. FTP yoksa yalnız SFTP.
function AccessRecipe({ view }: { view: AccessView }) {
    const { t } = useI18n();
    const c = view.connection;
    const ftp = ftpState(view) === 'usable';
    // The program opens the account's own root, with the site's folder in it
    // under the domain's name, so the folder setting is optional.
    const folderStep = c.startDir ? t('conndet.stepFolderOptional', { folder: c.startDir }) : null;
    return (
        <div className="rounded-xl border border-border bg-surface p-4 text-sm" data-access-recipe={ftp ? 'ftp' : 'sftp'}>
            <h4 className="font-semibold text-fg">{t('fileAccess.recipe.title')}</h4>
            <ol className="mt-2 list-decimal space-y-1 pl-5 text-fg-muted">
                <li>{t('fileAccess.recipe.step1')}</li>
                {ftp ? (
                    <>
                        <li>{t('fileAccess.recipe.step2', { host: c.ftpHost })}</li>
                        <li>{t('fileAccess.recipe.step3', { username: c.username })}</li>
                        {folderStep && <li>{folderStep}</li>}
                        <li>{t('fileAccess.recipe.step5', { host: c.sftpHost, port: c.sftpPort })}</li>
                    </>
                ) : (
                    <>
                        <li>{t('conndet.stepSFTP', { host: c.sftpHost, port: c.sftpPort })}</li>
                        <li>{t('conndet.stepSFTPLogon', { username: c.username })}</li>
                        {folderStep && <li>{folderStep}</li>}
                    </>
                )}
            </ol>
            {ftp && (
                <p className="mt-2 text-xs text-fg-subtle">
                    {t('fileAccess.recipe.note', { min: c.passiveMin, max: c.passiveMax })}
                </p>
            )}
        </div>
    );
}
