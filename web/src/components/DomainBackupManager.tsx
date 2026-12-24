import { lazy, Suspense, useEffect, useMemo, useState, type ReactNode } from 'react';
import {
    Archive, RefreshCw, Download, Trash2, RotateCcw,
    HardDrive, Database, Clock, Info, UploadCloud, type LucideIcon,
} from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { formatDateTime } from '../lib/dateFormat';
import type { TranslationKey } from '../i18n/en';
import { readApiError, refusalText, refusalToast, type ApiError } from '../lib/apiError';
import { useRefusal } from '../lib/useRefusal';
import { useNavigate } from '../router';
import { Button, CouldNotCheck, ErrorBanner, KnownEmpty, RemoteGate, ResultUnknown, inputClass } from './ui';
import { CurrentGate, StaleNotice, isStaleWrite, readCurrent, type Current } from './CurrentSettings';
import { decodeListIn, invalidate, mapRemote, useRemote } from '../lib/remote';
import { useLostAnswer } from '../lib/lostAnswer';
import { decodeDomainDatabases } from '../lib/domainDatabases';
import { saveDownload } from '../lib/download';
import { decodeSiteOverview, remoteEligibleBackupName, siteRemoteURL } from '../lib/remoteBackup';
import { confirmAction, followOperation, type OperationReport } from '../lib/confirmAction';
import { backupCreateSteps, backupRestoreSteps, followRequestProgress, resumeRequestProgress } from '../lib/requestProgress';
import { answerWasLost } from '../lib/requestIdentity';
import { useDraft } from './kit/save/draft';
import { ChangedMark, SaveBar, ServerMovedNote, changedRowClass } from './kit/save/SaveBar';
import { useSaveWords } from './kit/save/words';
import { sizeWord } from './kit/words';
import { BackupContentsNote, RestoreProgramOutcome, type ProgramOutcome } from './BackupContentsNote';
import {
    LARGE_BACKUP_BYTES, PROGRAM_AREA, areaWord, backupAreas, backupLeftOut, contentsBytes, decodeBackupContents,
    holdsProgram, leftOutWords, serviceAppName,
} from '../lib/backupContents';
import { fixed } from '../lib/decimal.ts';

// Remote copies (alpha.118): their own screen, fetched with this tab.
// Uzak kopyalar: kendi ekranı, bu sekmeyle birlikte getirilir.
const DomainRemoteBackups = lazy(() => import('./DomainRemoteBackups').then((module) => ({ default: module.DomainRemoteBackups })));

interface BackupItem {
    name: string;
    size: number;
    type: string;
    origin: 'manual' | 'scheduled' | 'pre_restore' | string;
    database_id?: number;
    legacy: boolean;
    restorable: boolean;
    created_at: string;
    // The package's format and what a version-3 package holds besides the
    // site's files (docs/SITE-BACKUP-CONTENTS-DESIGN.md). Absent before.
    format?: number;
    areas?: unknown;
    left_out?: unknown;
    left_out_more?: number;
}

interface DomainBackupManagerProps {
    domainId: number;
    domainName: string;
    readOnly?: boolean;
}

type BackupType = 'files' | 'database' | 'full';

// The three backup flavours, with categorical colours readable in both themes.
// Üç yedek türü; iki temada da okunur kategorik renklerle.
const backupTypes: { type: BackupType; icon: LucideIcon; labelKey: TranslationKey; descKey: TranslationKey; tone: string }[] = [
    { type: 'files', icon: HardDrive, labelKey: 'backup.files', descKey: 'backup.filesDesc', tone: 'text-primary bg-primary/10' },
    { type: 'database', icon: Database, labelKey: 'backup.database', descKey: 'backup.databaseDesc', tone: 'text-success bg-success/10' },
    { type: 'full', icon: Archive, labelKey: 'backup.full', descKey: 'backup.fullDesc', tone: 'text-warning bg-warning/15' },
];

const typeLabelKey: Record<string, TranslationKey> = {
    files: 'backup.type.files',
    database: 'backup.type.database',
    full: 'backup.type.full',
};

const originLabelKey: Record<string, TranslationKey> = {
    manual: 'backup.origin.manual',
    scheduled: 'backup.origin.scheduled',
    pre_restore: 'backup.origin.preRestore',
    pre_update: 'backup.origin.preUpdate',
};

// A refusal keeps the server's answer whole (code, action, reason), so the
// screen can say it with its own sentence and offer the fix.
// Ret, sunucunun yanitini butun olarak tasir.
class Refused extends Error {
    constructor(readonly problem: ApiError) { super(problem.message); }
}

async function readJSONResponse<T>(res: Response): Promise<T> {
    if (!res.ok) {
        throw new Refused(await readApiError(res));
    }
    const text = (await res.text()).trim();
    if (!text) return {} as T;

    let data: T & { success?: boolean; error?: string };
    try {
        data = JSON.parse(text);
    } catch {
        throw new Refused({ message: '' });
    }
    if (data.success === false || (data.error && data.success !== true)) {
        throw new Refused({ message: typeof data.error === 'string' ? data.error : '' });
    }
    return data;
}

const decodeBackups = (raw: unknown) => decodeListIn<BackupItem>(raw, 'backups');

const problemOf = (error: unknown): ApiError | null => error instanceof Refused ? error.problem : null;

// Real backups via the agent (tar/dump under /var/backups/celikpanel).
// Create, restore, download, delete — no invented rows.
// Agent üzerinden gerçek yedekler (/var/backups/celikpanel altında tar/dump).
// Oluştur, geri yükle, indir, sil — uydurma satır yok.
export function DomainBackupManager({ domainId, domainName, readOnly = false }: DomainBackupManagerProps) {
    const { t, locale } = useI18n();
    // The backups and the linked databases are read from the server; neither
    // is ever an empty list by default. "No backups yet" and "No linked
    // databases" are said only for an answer. A backup is made, restored or
    // deleted only against the list the server last sent, and a database or
    // full backup only for databases it named.
    // Yedekler ve bağlı veritabanları sunucudan okunur; hiçbiri varsayılan
    // olarak boş liste değildir. "Henüz yedek yok" ve "Bağlı veritabanı yok"
    // yalnız bir yanıt için söylenir.
    const backups = useRemote(`/api/v1/domains/${domainId}/backups`, decodeBackups);
    const databasesRead = useRemote(`/api/v1/domains/${domainId}/databases`, decodeDomainDatabases);
    const databasesRemote = mapRemote(databasesRead.remote, (value) => value.databases);
    const databases = databasesRemote.state === 'known' ? databasesRemote.value : [];
    const databasesKnown = databasesRemote.state === 'known';
    const databaseLoading = databasesRemote.state === 'loading';
    const [pickedDatabaseId, setSelectedDatabaseId] = useState('');
    // The picked database, as long as the server still lists it; otherwise the
    // first one it lists.
    // Sunucu hâlâ listeliyorsa seçilen veritabanı; yoksa listelediği ilki.
    const selectedDatabaseId = databases.some((database) => String(database.id) === pickedDatabaseId)
        ? pickedDatabaseId
        : databases[0] ? String(databases[0].id) : '';
    const [creating, setCreating] = useState<BackupType | null>(null);
    const [restoring, setRestoring] = useState<string | null>(null);
    const [deleting, setDeleting] = useState<string | null>(null);
    const [downloading, setDownloading] = useState<string | null>(null);
    const answer = useLostAnswer(() => backups.retry());
    // A local backup can also be sent to a remote destination when one may
    // hold this site's backups (the overview the remote section reads too).
    // Yerel yedek, bu siteyi tutabilecek bir uzak hedef varsa oraya da gönderilebilir.
    const remoteOverview = useRemote(siteRemoteURL(domainId), decodeSiteOverview);
    const remoteTargets = remoteOverview.remote.state === 'known' ? remoteOverview.remote.value.destinations.length : 0;
    const [sendName, setSendName] = useState<string | null>(null);
    // What a backup of this site holds, before one is made; and what the last
    // restore did with the site's program.
    // Bu sitenin yedeğinin neleri içereceği; son geri yüklemenin programla yaptığı.
    const contents = useRemote(`/api/v1/domains/${domainId}/backups/contents`, decodeBackupContents);
    const contentsKnown = contents.remote.state === 'known' ? contents.remote.value : null;
    const siteHasProgram = !!contentsKnown && (contentsKnown.program !== null || holdsProgram(contentsKnown.areas));
    // The site keeps more than its web files (a program, app data): the
    // cards say so instead of "website files only".
    const siteHasAreas = !!contentsKnown && contentsKnown.areas.length > 0;
    const [programOutcome, setProgramOutcome] = useState<ProgramOutcome | null>(null);

    const loading = backups.reading;
    const loadBackups = () => backups.retry();
    // A change needs the list as the server has it now, and no earlier change
    // whose result is still unknown.
    // Değişiklik, listenin sunucudaki güncel hâlini ve sonucu hâlâ bilinmeyen
    // önceki bir değişikliğin olmamasını ister.
    const listKnown = backups.remote.state === 'known' && !backups.reading && !answer.holding;
    const busy = creating !== null || restoring !== null || deleting !== null || downloading !== null;

    // The answer to a change: the server's refusal as its own sentence, a
    // body that says the change failed, or the data of a change that was made.
    // Değişikliğin yanıtı: sunucunun reddi kendi cümlesiyle, değişikliğin
    // başarısız olduğunu söyleyen gövde ya da yapılan değişikliğin verisi.
    // A refusal also stays above the list with its fix until the next change
    // succeeds (owner feedback 2026-10-31).
    const navigate = useNavigate();
    const { refusal, setRefusal } = useRefusal();
    const answered = async <T,>(res: Response, sentence: TranslationKey): Promise<T | null> => {
        try {
            const data = await readJSONResponse<T>(res);
            setRefusal(null);
            return data;
        } catch (error) {
            const problem = problemOf(error) ?? { message: '' };
            // Said once, in the banner (useRefusal): no notice repeats it.
            setRefusal({ problem, sentence });
            return null;
        }
    };

    // Creating a backup can take minutes: it runs in the locked progress
    // window with the server's steps (alpha.127, owner's order of 6 Nov 2026).
    // Yedek oluşturma dakikalar sürebilir: sunucunun adımlarıyla kilitli
    // ilerleme penceresinde çalışır.
    const createBackup = async (type: BackupType) => {
        if (readOnly || !listKnown || creating !== null) return;
        if (type === 'database' && !selectedDatabaseId) return;
        if (type !== 'files' && !databasesKnown) return;
        // A large files or full backup asks first, naming its size.
        const large = type !== 'database' && contentsKnown && contentsBytes(contentsKnown) >= LARGE_BACKUP_BYTES
            ? sizeWord(contentsBytes(contentsKnown), locale) : null;
        const progressTitle = t('opstep.backup.title', { name: domainName });
        const create = async (report: OperationReport) => {
            setCreating(type);
            const progress = followRequestProgress(report, backupCreateSteps(t), t, `backup.${domainId}`);
            try {
                const res = await answer.send(`/api/v1/domains/${domainId}/backups`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json', ...progress.headers },
                    body: JSON.stringify({
                        type,
                        ...(type === 'database' ? { database_id: Number(selectedDatabaseId) } : {}),
                    }),
                });
                progress.settle(res);
                if (!res) return;
                if (!(await answered<{ success?: boolean; error?: string }>(res, 'backup.createFailed'))) return;
                showToast('success', t('backup.created'));
                answer.settle();
                await loadBackups();
            } finally {
                progress.settle(null);
                setCreating(null);
            }
        };
        if (large) {
            await confirmAction({ message: t('bkc.confirmLarge', { size: large }), confirmLabel: t('bkc.confirmLargeLabel'), progressTitle, action: create });
        } else {
            await followOperation({ progressTitle, action: create });
        }
        setCreating(null);
    };

    // A backup or restore this tab started and the page reloaded during: the
    // locked window reopens at the server's step (reads only).
    // Sayfa yenilenirken süren yedekleme ya da geri yükleme yeniden izlenir.
    useEffect(() => {
        resumeRequestProgress({
            key: `backup.${domainId}`, labels: () => backupCreateSteps(t), t,
            progressTitle: () => t('opstep.backup.title', { name: domainName }), refusedSentence: 'backup.createFailed',
            ended: () => { void loadBackups(); },
        });
        resumeRequestProgress({
            key: `restore.${domainId}`, labels: () => backupRestoreSteps(t), t,
            progressTitle: (kept) => t('opstep.restore.title', { name: kept.backup ?? domainName }), refusedSentence: 'backup.restoreFailed',
            ended: () => { void loadBackups(); invalidate('databases'); },
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [domainId]);

    const restoreBackup = async (backup: BackupItem) => {
        if (readOnly || !listKnown) return;
        if (!backup.restorable) return;
        const areas = backupAreas(backup.areas);
        const withProgram = holdsProgram(areas);
        const apps = areas.filter((area) => area.name !== PROGRAM_AREA).map((area) => serviceAppName(area.name));
        const kept = [
            ...(withProgram ? [t('bkc.restore.secretsKept')] : siteHasProgram && backup.type !== 'database' ? [t('bkc.restore.programKept')] : []),
            ...(apps.length > 0 ? [t('bkc.restore.appsKept', { apps: apps.join(', ') })] : []),
        ];
        const message = t('backup.restoreConfirm', { name: backup.name }) + (withProgram ? '\n' + t('bkc.restore.stopStart') : '');
        await confirmAction({ message, tone: 'danger',
            lost: withProgram ? [t('bkc.restore.programLost')] : undefined, kept: kept.length > 0 ? kept : undefined,
            progressTitle: t('opstep.restore.title', { name: backup.name }),
            action: async (report) => {
                setRestoring(backup.name);
                const progress = followRequestProgress(report, backupRestoreSteps(t), t, `restore.${domainId}`, { backup: backup.name });
                try {
                    const res = await answer.send(`/api/v1/domains/${domainId}/backups/restore`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json', ...progress.headers },
                        body: JSON.stringify({ backup_name: backup.name }),
                    });
                    progress.settle(res);
                    if (!res) return;
                    setProgramOutcome(null);
                    const data = await answered<{ success?: boolean; error?: string; safety_backup?: BackupItem; program?: ProgramOutcome }>(res, 'backup.restoreFailed');
                    // The site changed: what a backup of it holds is read again.
                    void contents.retry();
                    if (!data) return;
                    const program = data.program;
                    if (program && program.state !== 'started' && program.state !== 'not_running') setProgramOutcome(program);
                    showToast('success', program?.state === 'started'
                        ? t('bkc.result.started')
                        : data.safety_backup
                            ? t('backup.restoredWithSafety', { name: data.safety_backup.name })
                            : t('backup.restored'));
                    answer.settle();
                    await loadBackups();
                    // A restore can bring databases back or replace them: the database
                    // lists and the dashboard's counter read again.
                    // Geri yükleme veritabanlarını getirebilir ya da değiştirebilir.
                    invalidate('databases');
                } finally {
                    progress.settle(null);
                    setRestoring(null);
                }
            },
        });
    };

    const deleteBackup = async (name: string) => {
        if (readOnly || !listKnown) return;
        await confirmAction({ message: t('backup.deleteConfirm', { name }), confirmLabel: t('common.delete'), tone: 'danger',
            action: async () => {
                setDeleting(name);
                try {
                    const res = await answer.send(`/api/v1/domains/${domainId}/backups?name=${encodeURIComponent(name)}`, {
                        method: 'DELETE',
                    });
                    if (!res) return;
                    if (!(await answered<{ success?: boolean; error?: string }>(res, 'backup.deleteFailed'))) return;
                    showToast('success', t('backup.deleted'));
                    answer.settle();
                    await loadBackups();
                } finally {
                    setDeleting(null);
                }
            },
        });
    };

    const downloadBackup = async (name: string) => {
        setDownloading(name);
        try {
            const refusal = await saveDownload(`/api/v1/domains/${domainId}/backups/download?name=${encodeURIComponent(name)}`, name);
            if (refusal) showToast('error', refusalText(refusal, t, 'backup.downloadFailed'), refusalToast(refusal, t, navigate));
        } finally {
            setDownloading(null);
        }
    };

    return (
        <div className="space-y-5">
            {/* Create */}
            {!readOnly && <section aria-busy={creating !== null}>
                <h3 className="mb-3 text-sm font-semibold text-fg">{t('backup.createTitle')}</h3>
                <BackupContentsNote contents={contents} databaseNames={databasesKnown ? databases.map((database) => database.name) : null} />
                <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
                    {backupTypes.filter(({ type }) => type === 'files').map(({ type, icon: Icon, labelKey, descKey, tone }) => (
                        <button
                            key={type}
                            type="button"
                            onClick={() => void createBackup(type)}
                            disabled={busy || !listKnown}
                            className="flex items-center gap-3 rounded-xl border border-border bg-surface p-4 text-left transition-colors hover:border-primary/40 hover:bg-surface-2 disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            <span className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-lg ${tone}`}>
                                <Icon className="h-5 w-5" aria-hidden="true" />
                            </span>
                            <span>
                                <span className="block text-sm font-semibold text-fg">{t(labelKey)}</span>
                                <span className="block text-xs text-fg-muted">{siteHasAreas ? t('bkc.filesDescAreas') : t(descKey)}</span>
                            </span>
                        </button>
                    ))}

                    <div className="rounded-xl border border-border bg-surface p-4">
                        <div className="mb-3 flex items-start gap-3">
                            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-success/10 text-success">
                                <Database className="h-5 w-5" aria-hidden="true" />
                            </span>
                            <span>
                                <span className="block text-sm font-semibold text-fg">{t('backup.database')}</span>
                                <span className="block text-xs text-fg-muted">{t('backup.databaseDesc')}</span>
                            </span>
                        </div>
                        <label htmlFor="backup-database" className="sr-only">{t('backup.databaseSelect')}</label>
                        <select
                            id="backup-database"
                            value={selectedDatabaseId}
                            onChange={(event) => setSelectedDatabaseId(event.target.value)}
                            disabled={busy || !databasesKnown || databases.length === 0}
                            className={`${inputClass} mb-2 field-md`}
                        >
                            {/* "No linked databases" is an option only for an
                                answer that lists none.
                                "Bağlı veritabanı yok" yalnız hiçbirini
                                listelemeyen yanıt için bir seçenektir. */}
                            {databaseLoading ? (
                                <option value="">{t('backup.loadingDatabases')}</option>
                            ) : !databasesKnown ? (
                                <option value="">{t('backup.databasesNotRead')}</option>
                            ) : databases.length === 0 ? (
                                <option value="">{t('backup.noDatabases')}</option>
                            ) : databases.map((database) => (
                                <option key={database.id} value={database.id}>
                                    {database.name} ({database.type})
                                </option>
                            ))}
                        </select>
                        <Button
                            type="button"
                            variant="secondary"
                            disabled={busy || !listKnown || !databasesKnown || !selectedDatabaseId}
                            onClick={() => void createBackup('database')}
                            className="w-full justify-center"
                        >
                            {creating === 'database' ? t('backup.creating') : t('backup.create')}
                        </Button>
                    </div>

                    <button
                        type="button"
                        onClick={() => void createBackup('full')}
                        disabled={busy || !listKnown || !databasesKnown}
                        className="flex items-center gap-3 rounded-xl border border-border bg-surface p-4 text-left transition-colors hover:border-primary/40 hover:bg-surface-2 disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-warning/15 text-warning">
                            <Archive className="h-5 w-5" aria-hidden="true" />
                        </span>
                        <span>
                            <span className="block text-sm font-semibold text-fg">{t('backup.full')}</span>
                            <span className="block text-xs text-fg-muted">
                                {siteHasAreas
                                    ? t('bkc.fullDescAreas', { count: databasesKnown ? String(databases.length) : '…' })
                                    : databasesKnown ? t('backup.fullDesc', { count: databases.length }) : t('backup.fullDescLoading')}
                            </span>
                        </span>
                    </button>
                </div>
                {databasesRemote.state === 'unknown' && (
                    <CouldNotCheck
                        className="mt-3"
                        text={t('backup.databasesUnknown')}
                        onRetry={() => void databasesRead.retry()}
                        busy={databasesRead.reading}
                    />
                )}
                {creating !== null && (
                    <p className="mt-3 flex items-center gap-2 text-sm text-primary" role="status" aria-live="polite">
                        <RefreshCw className="h-4 w-4 animate-spin" aria-hidden="true" />
                        {t('backup.creating')}
                    </p>
                )}
            </section>}

            <AutoBackupSection domainId={domainId} databaseCount={databases.length} readOnly={readOnly} />

            {/* List */}
            <section aria-busy={loading || busy}>
                <div className="mb-3 flex items-center justify-between">
                    <h3 className="text-sm font-semibold text-fg">{t('backup.existing')}</h3>
                    <button
                        type="button"
                        onClick={() => void loadBackups()}
                        disabled={loading || busy}
                        title={t('files.refresh')}
                        aria-label={t('files.refresh')}
                        className="rounded-md p-1.5 text-fg-muted hover:bg-surface-2 hover:text-fg disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} aria-hidden="true" />
                    </button>
                </div>

                <ResultUnknown answer={answer} className="mb-3" />
                <ErrorBanner className="mb-3" error={refusal?.problem ?? null} sentence={refusal?.sentence} />
                {refusal?.problem.vars?.program && (
                    <RestoreProgramOutcome failed outcome={{ state: refusal.problem.vars.program, reason: refusal.problem.vars.program_reason }} />
                )}
                {programOutcome && !refusal && <RestoreProgramOutcome outcome={programOutcome} />}

                <RemoteGate
                    remote={backups.remote}
                    checking={t('backup.checking')}
                    failed={t('backup.unknown')}
                    onRetry={() => void loadBackups()}
                    busy={loading}
                >
                {(shown) => shown.value.length === 0 ? (
                    <KnownEmpty of={shown} icon={Archive} title={t('backup.empty')} hint={readOnly ? undefined : t('backup.emptyHint')} />
                ) : (
                    <div className="space-y-2">
                        {shown.value.map((backup) => {
                            const typeDef = backupTypes.find((b) => b.type === backup.type);
                            const Icon = typeDef?.icon ?? Archive;
                            const restoreBlocked = !backup.restorable;
                            const blockedReason = backup.legacy && backup.type === 'database'
                                ? t('backup.legacyDatabaseUnrestorable')
                                : t('backup.notRestorable');
                            // What this backup holds besides the site's files, and
                            // whether it lacks the program this site has now.
                            const areas = backupAreas(backup.areas);
                            const leftWords = leftOutWords(t, backupLeftOut(backup.left_out), backup.left_out_more ?? 0, locale);
                            const lacksProgram = siteHasProgram && backup.type !== 'database' && !holdsProgram(areas);
                            return (
                                <div
                                    key={backup.name}
                                    className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-surface p-4"
                                >
                                    <div className="flex min-w-0 items-center gap-3">
                                        <span className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-lg ${typeDef?.tone ?? 'bg-surface-2 text-fg-muted'}`}>
                                            <Icon className="h-4 w-4" aria-hidden="true" />
                                        </span>
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-medium text-fg">{backup.name}</p>
                                            <div className="mt-0.5 flex flex-wrap items-center gap-3 text-xs text-fg-muted">
                                                <span className="flex items-center gap-1">
                                                    <Clock className="h-3 w-3" aria-hidden="true" />
                                                    {fmtDate(backup.created_at, locale)}
                                                </span>
                                                <span>{fmtSize(backup.size)}</span>
                                                <span className="rounded bg-surface-2 px-1.5 py-0.5">
                                                    {t(typeLabelKey[backup.type] ?? 'backup.type.full')}
                                                </span>
                                                <span className="rounded bg-surface-2 px-1.5 py-0.5">
                                                    {t(originLabelKey[backup.origin] ?? 'backup.origin.unknown')}
                                                </span>
                                                <span className="rounded bg-surface-2 px-1.5 py-0.5">
                                                    {t(backup.legacy || (lacksProgram && (backup.format ?? 0) < 3) ? 'backup.format.legacy' : 'backup.format.current')}
                                                </span>
                                                <span className={`rounded px-1.5 py-0.5 ${backup.restorable ? 'bg-success/10 text-success' : 'bg-warning/15 text-warning'}`}>
                                                    {t(backup.restorable ? 'backup.restorable.yes' : 'backup.restorable.no')}
                                                </span>
                                                {backup.database_id ? (
                                                    <span>{t('backup.databaseId', { id: backup.database_id })}</span>
                                                ) : null}
                                            </div>
                                            {areas.length > 0 && (
                                                <p className="mt-1 text-xs text-fg-muted">{t('bkc.row.holds', { list: areas.map((area) => areaWord(t, area, locale)).join(' · ') })}</p>
                                            )}
                                            {lacksProgram && (
                                                <p className="mt-1 text-xs text-warning" role="note">
                                                    {t((backup.format ?? 0) < 3 ? 'bkc.row.noProgramOld' : 'bkc.row.noProgram')}
                                                </p>
                                            )}
                                            {leftWords.length > 0 && (
                                                <p className="mt-1 text-xs text-fg-muted">{t('bkc.row.left', { list: leftWords.join('; ') })}</p>
                                            )}
                                            {restoreBlocked && (
                                                <p className="mt-1 text-xs text-warning" role="note">{blockedReason}</p>
                                            )}
                                        </div>
                                    </div>

                                    <div className="flex items-center gap-0.5">
                                        {!readOnly && (
                                            <button
                                                type="button"
                                                onClick={() => void restoreBackup(backup)}
                                                disabled={busy || restoreBlocked || !listKnown || shown.stale}
                                                title={restoreBlocked ? blockedReason : t('backup.restore')}
                                                aria-label={restoreBlocked ? blockedReason : t('backup.restore')}
                                                className="rounded-md p-2 text-fg-muted hover:bg-surface-2 hover:text-success disabled:cursor-not-allowed disabled:opacity-50"
                                            >
                                                {restoring === backup.name ? (
                                                    <RefreshCw className="h-4 w-4 animate-spin" aria-hidden="true" />
                                                ) : (
                                                    <RotateCcw className="h-4 w-4" aria-hidden="true" />
                                                )}
                                            </button>
                                        )}
                                        {!readOnly && remoteTargets > 0 && remoteEligibleBackupName(backup.name) && (
                                            <button
                                                type="button"
                                                onClick={() => setSendName(backup.name)}
                                                disabled={busy || shown.stale}
                                                title={t('rbak.send.button')}
                                                aria-label={t('rbak.send.rowLabel', { name: backup.name })}
                                                className="rounded-md p-2 text-fg-muted hover:bg-surface-2 hover:text-primary disabled:cursor-not-allowed disabled:opacity-50"
                                            >
                                                <UploadCloud className="h-4 w-4" aria-hidden="true" />
                                            </button>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => void downloadBackup(backup.name)}
                                            disabled={busy}
                                            title={t('backup.download')}
                                            aria-label={t('backup.download')}
                                            className="rounded-md p-2 text-fg-muted hover:bg-surface-2 hover:text-primary disabled:cursor-not-allowed disabled:opacity-50"
                                        >
                                            {downloading === backup.name
                                                ? <RefreshCw className="h-4 w-4 animate-spin" aria-hidden="true" />
                                                : <Download className="h-4 w-4" aria-hidden="true" />}
                                        </button>
                                        {!readOnly && (
                                            <button
                                                type="button"
                                                onClick={() => void deleteBackup(backup.name)}
                                                disabled={busy || !listKnown || shown.stale}
                                                title={t('backup.delete')}
                                                aria-label={t('backup.delete')}
                                                className="rounded-md p-2 text-fg-muted hover:bg-surface-2 hover:text-danger disabled:cursor-not-allowed disabled:opacity-50"
                                            >
                                                {deleting === backup.name
                                                    ? <RefreshCw className="h-4 w-4 animate-spin" aria-hidden="true" />
                                                    : <Trash2 className="h-4 w-4" aria-hidden="true" />}
                                            </button>
                                        )}
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                )}
                </RemoteGate>
            </section>

            <Suspense fallback={null}>
                <DomainRemoteBackups domainId={domainId} readOnly={readOnly} sendName={sendName} onSendClosed={() => setSendName(null)} />
            </Suspense>

            <p className="flex items-start gap-2 text-xs text-fg-subtle">
                <Info className="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                {t('backup.storageNote', { domain: domainName })}
            </p>
        </div>
    );
}

function fmtSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${fixed(bytes / 1024, 1)} KB`;
    if (bytes < 1024 * 1024 * 1024) return `${fixed(bytes / (1024 * 1024), 1)} MB`;
    return `${fixed(bytes / (1024 * 1024 * 1024), 2)} GB`;
}

function fmtDate(dateStr: string, locale: string): string {
    return formatDateTime(new Date(dateStr), locale) || dateStr;
}

interface BackupSchedule {
    enabled?: boolean;
    frequency?: 'daily' | 'weekly';
    backup_type?: 'files' | 'full';
    retention?: number;
    last_run?: string | null;
    last_attempt?: string | null;
    last_status?: string | null;
    last_error?: string | null;
    // Identifies the settings this schedule was read at; writes carry it back.
    // Bu zamanlamanın okunduğu ayarları tanımlar; yazılar onu geri taşır.
    version: string;
}

type AutoFields = { enabled: boolean; frequency: 'daily' | 'weekly'; backup_type: 'files' | 'full'; retention: number };

// Automatic backups: turn a daily/weekly schedule on for this domain and pick
// how many copies to keep. The panel runs it in the background; older copies
// beyond the retention are pruned. Reads and writes the schedule endpoint.
//
// alpha.132: the settings are a draft over the schedule last read. Nothing is
// sent until Save; Discard puts the server's values back; leaving with a
// change asks first. Save writes the schedule (or turns it off) with the
// version it was read at; a schedule changed meanwhile is refused and said,
// and a lost answer keeps the draft and holds Save until it is read again.
//
// Otomatik yedekler: bu domain için günlük/haftalık zamanlamayı aç ve kaç
// kopya tutulacağını seç. Ayarlar son okunan zamanlamanın üzerinde bir
// taslaktır; Kaydet'e dek hiçbir şey gönderilmez.
function AutoBackupSection({
    domainId,
    databaseCount,
    readOnly = false,
}: {
    domainId: number;
    databaseCount: number;
    readOnly?: boolean;
}) {
    const { t, locale } = useI18n();
    const say = useSaveWords();
    // The schedule as the server holds it. Until it is known the section shows
    // no form: "off / daily / files / 7" on screen after a failed read was one
    // click away from replacing the real schedule.
    // Sunucunun tuttuğu zamanlama. Bilinene kadar bölüm form göstermez.
    const [current, setCurrent] = useState<Current<BackupSchedule>>({ state: 'loading' });
    const [scheduleRefusal, setScheduleRefusal] = useState<ApiError | null>(null);
    const [stale, setStale] = useState(false);
    const url = `/api/v1/domains/${domainId}/backups/schedule`;
    const schedule = current.state === 'known' ? current.value : null;
    // A schedule that is off carries no choices; turning it on starts from
    // daily, files, 7 copies.
    // Kapalı zamanlama seçim taşımaz; açmak günlük, dosyalar, 7 kopyadan başlar.
    const known = useMemo<AutoFields | null>(() => schedule && {
        enabled: Boolean(schedule.enabled),
        frequency: schedule.frequency || 'daily',
        backup_type: schedule.backup_type || 'files',
        retention: schedule.retention || 7,
    }, [schedule]);
    const draft = useDraft(known);
    const values = draft.values;
    const enabled = Boolean(schedule?.enabled);
    const lastStatus = schedule?.last_status;
    const lastAttempt = schedule?.last_attempt;
    const lastRun = schedule?.last_run;
    const busy = draft.saving || readOnly;

    const load = async () => {
        setCurrent({ state: 'loading' });
        const next = await readCurrent<BackupSchedule>(url);
        if (next.state === 'known') setStale(false);
        setCurrent(next);
    };

    useEffect(() => {
        void load();
    }, [domainId]);

    // Both writes carry the version the schedule was read at; the server
    // refuses them when the schedule is no longer that one.
    // İki yazı da zamanlamanın okunduğu sürümü taşır.
    const save = () => void draft.save(async (_changes, next) => {
        if (readOnly || !schedule) return 'refused';
        const off = !next.enabled;
        let r: Response;
        try {
            r = off
                ? await fetch(`${url}?version=${encodeURIComponent(schedule.version)}`, { method: 'DELETE' })
                : await fetch(url, {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ frequency: next.frequency, backup_type: next.backup_type, retention: next.retention, version: schedule.version }),
                });
        } catch {
            // No answer: whether the schedule changed is not known.
            return 'unknown';
        }
        if (answerWasLost(r)) return 'unknown';
        if (!r.ok) {
            const error = await readApiError(r);
            if (isStaleWrite(error)) setStale(true);
            else setScheduleRefusal(error); // said once, in its banner
            return 'refused';
        }
        let version: unknown;
        try {
            version = ((await r.json()) as { version?: unknown }).version;
        } catch {
            version = undefined;
        }
        if (typeof version !== 'string') {
            // Accepted, but what the server holds now is not known: read it.
            void load();
            return 'unknown';
        }
        setCurrent({
            state: 'known',
            value: off
                ? { enabled: false, version }
                : { ...schedule, enabled: true, frequency: next.frequency, backup_type: next.backup_type, retention: next.retention, version },
        });
        setScheduleRefusal(null);
        showToast('success', t(off ? 'backup.auto.off' : 'backup.auto.saved'));
        return 'saved';
    });

    // Turning the schedule off gives up the choices made under it: they would
    // not be saved.
    // Zamanlamayı kapatmak altındaki seçimlerden vazgeçer: kaydedilmezlerdi.
    const turn = (on: boolean) => {
        draft.set('enabled', on);
        if (!on) for (const field of ['frequency', 'backup_type', 'retention'] as const) draft.take(field);
    };

    const words = {
        frequency: (value: string) => t(value === 'weekly' ? 'backup.auto.weekly' : 'backup.auto.daily'),
        backup_type: (value: string) => t(value === 'full' ? 'backup.type.full' : 'backup.type.files'),
        retention: (value: number) => String(value),
    };
    const field = (name: 'frequency' | 'backup_type' | 'retention', label: string, control: ReactNode) => (
        <div className={`rounded-r px-2 py-1 text-sm ${draft.isChanged(name) ? changedRowClass : ''}`}>
            <label>
                <span className="mb-1 block text-xs text-fg-muted">
                    {label}
                    {draft.isChanged(name) && <ChangedMark />}
                </span>
                {control}
            </label>
            {draft.isMoved(name) && draft.base && (
                <ServerMovedNote value={words[name](draft.base[name] as never)} onTake={() => draft.take(name)} />
            )}
        </div>
    );

    return (
        <section className="rounded-xl border border-border bg-surface p-5" aria-busy={current.state === 'loading' || draft.saving}>
            <div className="mb-1 flex items-center gap-2">
                <Clock className="h-4 w-4 text-primary" aria-hidden="true" />
                <h3 className="text-sm font-semibold text-fg">{t('backup.auto.title')}</h3>
                {enabled && (
                    <span className="ml-auto rounded-md bg-success/10 px-2 py-0.5 text-xs font-medium text-success">
                        {t('backup.auto.on')}
                    </span>
                )}
            </div>
            <p className="mb-4 text-sm text-fg-muted">{t('backup.auto.desc')}</p>

            <CurrentGate state={current.state} unknownKey="backup.auto.unknown" onRetry={load} />
            {schedule && values && <>
            {stale && <StaleNotice textKey="backup.auto.stale" onReload={load} />}
            <ErrorBanner error={scheduleRefusal} sentence="backup.auto.saveFailed" />

            <div className={`mb-3 rounded-r px-2 py-1 ${draft.isChanged('enabled') ? changedRowClass : ''}`}>
                <label className="flex cursor-pointer items-center gap-3 text-sm text-fg">
                    <input type="checkbox" checked={values.enabled} disabled={busy} onChange={(e) => turn(e.target.checked)} className="h-4 w-4 accent-primary" />
                    <span>
                        {t('backup.auto.switch')}
                        {draft.isChanged('enabled') && <ChangedMark switched={values.enabled} />}
                    </span>
                </label>
                {draft.isMoved('enabled') && draft.base && (
                    <ServerMovedNote value={say(draft.base.enabled ? 'on' : 'off')} onTake={() => draft.take('enabled')} />
                )}
            </div>

            {values.enabled && (
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                    {field('frequency', t('backup.auto.frequency'),
                        <select disabled={busy} value={values.frequency} onChange={(e) => draft.set('frequency', e.target.value as 'daily' | 'weekly')} className={`${inputClass} field-sm`}>
                            <option value="daily">{t('backup.auto.daily')}</option>
                            <option value="weekly">{t('backup.auto.weekly')}</option>
                        </select>)}
                    {field('backup_type', t('backup.auto.type'),
                        <select disabled={busy} value={values.backup_type} onChange={(e) => draft.set('backup_type', e.target.value as 'files' | 'full')} className={`${inputClass} field-sm`}>
                            <option value="files">{t('backup.type.files')}</option>
                            <option value="full">{t('backup.type.full')}</option>
                        </select>)}
                    {field('retention', t('backup.auto.retention'),
                        <input disabled={busy} type="number" min={1} max={60} value={values.retention} onChange={(e) => draft.set('retention', Math.max(1, Math.min(60, parseInt(e.target.value) || 1)))} className={`${inputClass} field-xs`} />)}
                </div>
            )}

            {values.enabled && values.backup_type === 'full' && (
                <p className="mt-2 text-xs text-fg-subtle">
                    {t('backup.auto.fullHint', { count: databaseCount })}
                </p>
            )}

            {enabled && lastStatus === 'running' && (
                <p className="mt-2 rounded-lg bg-primary/10 px-3 py-2 text-xs text-primary" role="status">
                    {t('backup.auto.running')}
                </p>
            )}

            {enabled && lastStatus === 'failed' && (
                <p className="mt-2 rounded-lg bg-danger/10 px-3 py-2 text-xs text-danger" role="alert">
                    {t(
                        schedule.last_error === 'BACKUP_JOB_TIMED_OUT'
                            ? 'backup.auto.timedOut'
                            : 'backup.auto.failed',
                        { time: lastAttempt ? formatDateTime(new Date(lastAttempt.replace(' ', 'T')), locale) : '—' },
                    )}
                </p>
            )}

            {enabled && lastStatus === 'success' && lastRun && (
                <p className="mt-2 text-xs text-fg-subtle">
                    {t('backup.auto.lastRun', { time: formatDateTime(new Date(lastRun.replace(' ', 'T')), locale) })}
                </p>
            )}

            <SaveBar
                className="-mx-5 px-5 pb-0"
                count={draft.count}
                saving={draft.saving}
                blockedBy={stale ? say('stale') : undefined}
                unknown={draft.outcome === 'unknown' ? { held: draft.held, checking: false, onCheck: () => void load() } : undefined}
                onSave={save}
                onDiscard={draft.reset}
            />
            </>}
        </section>
    );
}
