import { useCallback, useEffect, useId, useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { ClipboardPaste, Cpu, ExternalLink, KeyRound, Loader2, Play, Plus, RefreshCw, Rocket, RotateCw, ScrollText, Settings2, Square, Trash2, X } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { Button, Dialog, ErrorBanner, Field, RemoteGate, inputClass } from './ui';
import { apiErrorText, readApiError, type ApiError } from '../lib/apiError';
import { LOADING, invalidate, lastKnown, readRemote, useRefreshEvery, useRereadWhileRechecking, type Remote, type RemoteHandle } from '../lib/remote';
import { startVisibleReads } from '../lib/visibleReads';
import { newOperationID } from '../lib/serviceApps';
import { confirmAction, followOperation, type OperationEnd, type OperationReport, type OperationStep } from '../lib/confirmAction';
import {
    RUNTIME_DETAIL_REASONS,
    RUNTIME_REFUSED_ENV_KEYS,
    RUNTIME_REFUSED_ENV_PREFIXES,
    RUNTIME_STATE_GUIDANCE,
    argsFromText,
    argsValid,
    callableValid,
    decodeLogLines,
    decodeRuntimeApps,
    entryValid,
    envKeyProblem,
    envLooksSecret,
    healthPathValid,
    maxWorkers,
    parseEnvPaste,
    parseRequirementsRefusal,
    pythonInstallCures,
    pythonWhy,
    runtimeVisitors,
    type EnvPasteProblem,
    type RuntimeApp,
    type RuntimeAppsView,
    type RuntimeKindView,
    type RuntimeOperation,
} from '../lib/runtimeApps';
import { RuntimeAppRisk } from './RuntimeAppRisk';
import { sandboxGapText } from '../lib/mailBlock';
import { PasswordInput } from './PasswordInput';
import { AdminInstallLink } from './AdminInstallLink';
import { useDraft } from './kit/save/draft';
import { ChangedMark, SaveBar, changedRowClass } from './kit/save/SaveBar';
import { confirmLeaveIfDirty, useLeaveGuard } from './kit/save/leaveGuard';
import { useSaveWords } from './kit/save/words';
import { answerWasLost } from '../lib/requestIdentity';
import { CopyCommand } from './CopyCommand';
import type { Place } from './domain/sections';

// The domain's "Programs" tab (alpha.119, docs/RUNTIME-APPS.md): a program the
// customer uploads (Go, Rust, any program for this server) or a Python web app
// (Django, Flask, FastAPI, built into its own environment from PyPI) runs as
// the site's own account in the site sandbox and opens over HTTPS at this
// domain. What stands in the way comes first, each with its reason, who acts, the next
// action and how work resumes (D-024); then the running or last operation;
// then the program with its actions, or the form that creates it.
//
// The server answers every read; this page never starts anything by reading.
// The first read and the person's own Refresh ask the program's health path
// once (`?health=1`); the reads every few seconds while an operation runs do
// not. A deploy or removal whose answer was lost is sent again with the same
// operation identity, so the server answers the same operation.
//
// Alan adının "Programlar" sekmesi. Önce engeller (neden, kim, sonraki adım,
// nasıl sürer), sonra işlem, sonra program. Sağlık yolu yalnız ilk okumada ve
// kişinin kendi Yenile'sinde bir kez sorulur; yoklamada asla.

async function sendJSON(url: string, method: string, body: unknown): Promise<Response | null> {
    try {
        return await fetch(url, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    } catch {
        return null;
    }
}

type Tone = 'warning' | 'danger' | 'info';
function Notice({ tone = 'warning', children }: { tone?: Tone; children: ReactNode }) {
    const palette = tone === 'danger' ? 'border-danger/30 bg-danger/10 text-danger' : tone === 'info' ? 'border-border bg-surface-2 text-fg-muted' : 'border-warning/30 bg-warning/10 text-warning';
    return <div className={`rounded-lg border px-3 py-2.5 text-sm ${palette}`}>{children}</div>;
}

type Translate = (key: TranslationKey, vars?: Record<string, string | number>) => string;
type After = (res: Response | null) => Promise<boolean>;

const toneOf = (cls: string | undefined): Tone => (cls === 'verified_failure' ? 'danger' : cls === 'prerequisite' ? 'warning' : 'info');

// The words of a state or of an operation's failure reason that is a state:
// the reason, who acts, the next action and how work resumes.
// alpha.127: where the administrator acts on a state that names them, and the
// page that holds the action. Anyone else keeps the state's own words.
// Yöneticinin bir durumda nerede işlem yaptığı.
const CATALOG = '/addons?view=catalog';
const ADMIN_NEXT: Record<string, { to: string; label: TranslationKey }> = {
    held: { to: CATALOG, label: 'adminNext.openCatalog' },
    sandbox_reduced: { to: CATALOG, label: 'adminNext.openCatalog' },
    not_offered: { to: CATALOG, label: 'adminNext.openCatalog' },
    suspended: { to: '/users', label: 'adminNext.openUsers' },
    oom: { to: CATALOG, label: 'adminNext.openCatalog' },
    wheel_unavailable: { to: CATALOG, label: 'adminNext.openCatalog' },
};
// The plan leaves the kind out: the administrator includes it under Users.
const ADMIN_PLAN: { to: string; label: TranslationKey } = { to: '/users', label: 'adminNext.openUsers' };
// States whose "who acts" names the administrator: said as "you" to them.
const ADMIN_WHO = new Set(['administrator', 'grantor', 'youThenAdministrator']);

// not_offered (6 Dec 2026, the lab's D1): new use is closed, what runs is not.
// The server's Start and Restart gate (runtimeStartRefusal) does not look at
// the offer, so the words say that what runs keeps running and a deployed
// program can be started, stopped and restarted, and only Deploy and saving
// the settings wait: true whether it runs, is stopped or was never deployed
// (round 6). The words name the kind (vars.kind: uploaded programs or Python
// apps). Two cases, told apart by the kind's refused_by: the server-wide
// offer is closed (stale after a release changed the risk summary, or
// withdrawn), and only the administrator acts; or the plan leaves the kind
// out (grantor given), and its grantor acts, named as the top block names them.
// Sunulmayan tür: çalışan çalışır, yayına alınmış program başlatılır; yalnız
// Yayına al ve ayarları kaydetmek bekler. Sunucu genelindeki teklif kapalıysa
// yönetici, plan dışarıda bıraktıysa onu veren kişi işlem yapar.
// startClosed (6 Dec 2026, review N1): where the same card says the program is
// held, suspended or waits for an accepted sandbox, "can still be started" is
// not said.
// The words of a state, one source (6 Dec 2026): the tab's box draws them,
// and the progress window's ending says the same sentences as text.
// Bir durumun sözleri tek kaynaktan: sekmenin kutusu ve ilerleme penceresi
// aynı cümleleri söyler.
interface GuideWords {
    reason: string; gaps?: string; who: string; adminWho: boolean; next: string; resume: string;
    step?: { to: string; label: TranslationKey }; adminNext?: string; install: boolean;
}
interface GuideFacts { grantor?: string; startClosed?: boolean; gaps?: string }

function guideWords(code: string, vars: Record<string, string | number>, t: Translate, { grantor, startClosed = false, gaps }: GuideFacts): GuideWords | null {
    const guide = RUNTIME_STATE_GUIDANCE[code];
    if (!guide) return null;
    const plan = code === 'not_offered' && grantor !== undefined;
    const words = plan ? 'not_included' : code;
    const provider = plan ? /^your provider \((.+)\)$/.exec(grantor ?? '') : null;
    const said = plan ? { ...vars, grantor: grantorWords(grantor, t) } : vars;
    const step = plan ? ADMIN_PLAN : ADMIN_NEXT[code];
    return {
        reason: t(('runtime.state.' + words) as TranslationKey, vars) + (code === 'not_offered' && !startClosed ? ' ' + t('runtime.state.keeps') : ''),
        gaps: code === 'sandbox_reduced' ? gaps : undefined,
        who: provider ? t('runtime.who.provider', { name: provider[1] }) : t(('runtime.who.' + guide.who) as TranslationKey),
        adminWho: ADMIN_WHO.has(guide.who),
        next: t(('runtime.state.' + words + '.next') as TranslationKey, said),
        resume: t(('runtime.state.' + words + '.resume') as TranslationKey, vars),
        step, adminNext: step ? t(('adminNext.runtime.next.' + words) as TranslationKey, vars) : undefined,
        install: code === 'runtime_missing',
    };
}

/** The same words as lines of text, as the reader's role reads them in the box. */
function guideLines(words: GuideWords, t: Translate, admin: boolean, visitors: string): string[] {
    return [
        [words.reason, words.gaps, visitors].filter(Boolean).join(' '),
        `${t('runtime.label.who')} ${admin && words.adminWho ? t('adminNext.you') : words.who}`,
        `${t('runtime.label.next')} ${admin && words.adminNext ? words.adminNext : words.next}`,
        `${t('runtime.label.resume')} ${words.resume}`,
    ];
}

function Guidance({ code, vars, grantor, startClosed = false, gaps, visitors }: { code: string; vars: Record<string, string | number>; grantor?: string; startClosed?: boolean; gaps?: string; visitors?: string }) {
    const { t } = useI18n();
    const words = guideWords(code, vars, t, { grantor, startClosed, gaps });
    if (!words) return <p>{t('runtime.state.other', { code })}</p>;
    return (
        <div className="space-y-1">
            <p>{words.reason}{words.gaps && <span data-runtime-gaps="">{' ' + words.gaps}</span>}{visitors && <span data-runtime-visitors="">{' ' + visitors}</span>}</p>
            <p><span className="font-medium">{t('runtime.label.who')}</span> {words.adminWho ? <AdminInstallLink admin={t('adminNext.you')} fallback={words.who} /> : words.who}</p>
            <p><span className="font-medium">{t('runtime.label.next')}</span> {words.step
                ? <AdminInstallLink to={words.step.to} label={t(words.step.label)} admin={words.adminNext} fallback={words.next} />
                : words.install ? <>{words.next} <AdminInstallLink component="python" /></> : words.next}</p>
            <p><span className="font-medium">{t('runtime.label.resume')}</span> {words.resume}</p>
        </div>
    );
}

// What the site's visitors get now, where this problem changes it (lib's
// runtimeVisitors); '' where nothing true can be said.
// Sitenin ziyaretçilerinin şu anda ne aldığı.
function visitorsText(code: string, view: RuntimeAppsView, t: Translate): string {
    const said = view.app ? runtimeVisitors(code, view.app, view.operation) : null;
    return said ? t(('runtime.visitors.' + said.key) as TranslationKey, { domain: view.domain, status: said.status ?? '' }) : '';
}

// A start failure of an uploaded program also names the runtimes that compile
// code while they run: the program kind's sandbox forbids writable and
// executable memory (MemoryDenyWriteExecute, sitesandbox/directives.go), so
// Node.js stops at start there unless the program's setting "compiles code
// while it runs" is on (D-049). With the setting off the note names the likely
// cause and the one action: "Turn it on in Settings" (it opens Settings with
// the box ticked as an unsaved change; the person presses Save, then Deploy)
// where the right is granted, or who opens the right. With the setting on the
// note is not shown, unless the server's owner put the restriction back with
// their own setting: then it names that cause and who acts. Python apps do
// not have that setting.
// Yüklenen programın başlama hatası, çalışırken derleyen ortamları anar ve tek
// eylemi sunar; ayar açıkken not gösterilmez (sunucu sahibi kısıtı geri
// koyduysa o neden söylenir).
const START_FAILURES = new Set(['start_failed', 'restart_loop']);

/** What the start-failure note needs: the program's setting, whether the running unit follows it, the right and the way to its box. */
interface JitContext { on: boolean; applied?: string; granted: boolean; grantor?: string; turnOn?: () => void }

/** The one action ("Turn it on in Settings", with what follows it) where the right is granted, or who opens the right. */
function JitAction({ jit }: { jit?: JitContext }) {
    const { t } = useI18n();
    if (jit?.granted && jit.turnOn) {
        return (
            <div className="space-y-0.5">
                <button type="button" className="text-sm font-medium text-primary underline underline-offset-4" data-runtime-jit-turn-on="" onClick={jit.turnOn}>{t('runtime.jit.turnOn')}</button>
                <p className="text-xs" data-runtime-jit-turn-on-hint="">{t('runtime.jit.turnOnHint')}</p>
            </div>
        );
    }
    return <p data-runtime-jit-grantor="">{t('runtime.jit.askGrantor', { grantor: grantorWords(jit?.grantor, t) })}</p>;
}

function JitNote({ code, program, jit }: { code: string; program: boolean; jit?: JitContext }) {
    const { t } = useI18n();
    if (!program || !START_FAILURES.has(code)) return null;
    if (jit?.on) {
        if (jit.applied !== 'owner') return null;
        return <p className="mt-1" data-runtime-jit-failure="" data-runtime-jit-owner-cause="">{t('runtime.jit.ownerCause')}</p>;
    }
    return (
        <div className="mt-1 space-y-1" data-runtime-jit-failure="">
            <p>{t('runtime.jit.cause')}</p>
            <JitAction jit={jit} />
        </div>
    );
}

// gaps (6 Dec 2026): the sandbox_reduced state names what is missing in plain
// words (the gaps' own sentences), never as codes; the risk summary below is
// folded while a program exists.
function StateNotice({ code, vars, program, jit, grantor, startClosed, gaps, visitors }: { code: string; vars: Record<string, string | number>; program: boolean; jit?: JitContext; grantor?: string; startClosed?: boolean; gaps?: string; visitors?: string }) {
    const { t } = useI18n();
    const cls = RUNTIME_STATE_GUIDANCE[code]?.class ?? 'unknown';
    return (
        <Notice tone={toneOf(cls)}>
            <p className="mb-1 text-xs font-semibold uppercase tracking-wide">{t(('runtime.class.' + cls) as TranslationKey)}</p>
            <Guidance code={code} vars={vars} grantor={grantor} startClosed={startClosed} gaps={gaps} visitors={visitors} />
            <JitNote code={code} program={program} jit={jit} />
        </Notice>
    );
}

// The start-failure note as text, for the progress window's ending (the box
// draws JitNote): the same sentences; the window's own button "Turn it on in
// Settings" stands where the right is granted.
function jitNoteText(code: string, program: boolean, jit: JitContext | undefined, t: Translate): string {
    if (!program || !START_FAILURES.has(code)) return '';
    if (jit?.on) return jit.applied === 'owner' ? t('runtime.jit.ownerCause') : '';
    return t('runtime.jit.cause') + (jit?.granted && jit.turnOn ? '' : ' ' + t('runtime.jit.askGrantor', { grantor: grantorWords(jit?.grantor, t) }));
}

// A refused change: the screen's words, and the server's own sentence beside
// them when it carries the one detail that matters (which argument, which key).
function Refusal({ error }: { error: ApiError | null }) {
    const { t } = useI18n();
    if (!error) return null;
    const refined = 'err.RUNTIME_APP.' + (error.reason ?? '');
    const worded = error.code === 'RUNTIME_APP' && t(refined as TranslationKey) !== refined;
    const detail = error.code === 'RUNTIME_APP' && error.message && worded && RUNTIME_DETAIL_REASONS.has(error.reason ?? '');
    return (
        <div className="space-y-1">
            <ErrorBanner error={error} />
            {/* alpha.127: a refusal for a hold sends the administrator to where it is lifted. */}
            {error.code === 'RUNTIME_APP' && error.reason === 'held' && <AdminInstallLink to={CATALOG} label={t('adminNext.openCatalog')} />}
            {detail && <p className="text-xs text-fg-muted">{t('runtime.serverSaid', { message: error.message })}</p>}
        </div>
    );
}

// offerNew (alpha.138): false where the site's type refuses a new program
// (sections.ts NEW_REFUSED_ON); the card then shows only the program the
// domain already holds, so it can be managed and removed, and no form.
// deployRefused: an AI app record is on the domain, so the server refuses a
// deploy (it would take the domain from the app): no deploy is offered.
// notServing: the domain does not serve this program (its type is another
// kind), so the site is not opened as the program's.
// Each comes from the domain's type and records (ProgramsSection.tsx).
// goTo (5 Dec 2026): opens another part of the domain's page (Files → FTP,
// SFTP and SSH, where the SFTP login is); without it the words still name it.
export function DomainRuntimeApps({ domainId, offerNew = true, deployRefused = false, notServing = false, goTo, isAdmin = false }: {
    domainId: number; domainName: string; offerNew?: boolean; deployRefused?: boolean; notServing?: boolean; goTo?: (place: Place) => void;
    // alpha.159: paths on the server and the service's unit name are the
    // administrator's; a customer reads what they mean, not where they are.
    // Sunucudaki yollar ve hizmet adı yöneticinindir.
    isAdmin?: boolean;
}) {
    const { t } = useI18n();
    const base = `/api/v1/domains/${domainId}/runtime-apps`;
    const [remote, setRemote] = useState<Remote<RuntimeAppsView>>(LOADING);
    const [reading, setReading] = useState(false);
    const [failure, setFailure] = useState<ApiError | null>(null);
    const [lost, setLost] = useState(false);
    const latest = useRef(remote);
    latest.current = remote;
    const run = useRef(0);

    // health: only the first read and the person's own Refresh ask the
    // program's health path; every other read (polling, after a change) does
    // not. A newer read replaces an older one still on its way.
    const load = useCallback(async (health: boolean): Promise<Remote<RuntimeAppsView>> => {
        const mine = ++run.current;
        setReading(true);
        const next = await readRemote(base + (health ? '?health=1' : ''), decodeRuntimeApps, latest.current);
        if (run.current === mine) {
            setRemote(next);
            setReading(false);
        }
        return next;
    }, [base]);
    const shownView = lastKnown(remote);
    useRereadWhileRechecking(shownView?.value.rechecking === true, shownView?.observedAt, () => void load(false));

    useEffect(() => {
        void load(true);
        return () => { run.current++; };
    }, [load]);

    const shown = lastKnown(remote)?.value;
    const running = shown?.operation?.state === 'running';
    // 5 Dec 2026: a program that has just been started (Start, Restart, a
    // saved environment) and does not listen yet is read again until it
    // listens or its start wait has passed; the server then names what stands.
    const starting = shown?.app?.starting === true;
    // Polling only reads, never with the health check, and only while an
    // operation runs on the server or the program is starting. While this
    // person's own progress window follows the action (6 Dec 2026), its reads
    // are the tab's reads, so the tab does not read a second time.
    const [following, setFollowing] = useState(false);
    const poll: RemoteHandle<unknown> = { remote, reading, retry: () => load(false) };
    useRefreshEvery(poll, 4000, (running || starting) && !following);
    // The slow read while someone else clears a notice (see waitsOnOthers),
    // and the progress window's reads.
    const reread = useCallback(() => load(false), [load]);

    // An operation that finished changed the site's type: the domain list and
    // its tabs read again.
    const lastOp = useRef<string | undefined>(undefined);
    useEffect(() => {
        const now = shown?.operation ? shown.operation.id + ':' + shown.operation.state : undefined;
        if (lastOp.current && lastOp.current.endsWith(':running') && now !== lastOp.current) invalidate('domains');
        lastOp.current = now;
    }, [shown?.operation?.id, shown?.operation?.state]);

    const after: After = async (res) => {
        if (!res) {
            setLost(true);
            await load(false);
            return false;
        }
        setLost(false);
        if (!res.ok) {
            setFailure(await readApiError(res));
            await load(false);
            return false;
        }
        setFailure(null);
        await load(false);
        return true;
    };

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <h3 className="flex items-center gap-2 text-base font-semibold text-fg"><Cpu className="h-5 w-5 text-primary" />{t('runtime.title')}</h3>
                    <p className="mt-1 text-sm text-fg-muted">{t('runtime.desc')}</p>
                </div>
                <Button icon={RefreshCw} loading={reading && !running} disabled={reading} title={t('runtime.refreshNote')} onClick={() => void load(true)}>
                    {t('runtime.refresh')}
                </Button>
            </div>
            {lost && <Notice tone="info">{t('runtime.lost')}</Notice>}
            <Refusal error={failure} />
            <RemoteGate remote={remote} checking={t('runtime.checking')} failed={t('runtime.unknown')} onRetry={() => void load(true)} busy={reading}>
                {(view) => <Body view={view.value} base={base} after={after} offerNew={offerNew} deployRefused={deployRefused} notServing={notServing} upload={{ domainId, goTo, isAdmin }} reread={reread}
                    following={following} setFollowing={setFollowing} />}
            </RemoteGate>
        </div>
    );
}

function grantorWords(grantor: string | undefined, t: Translate): string {
    const provider = /^your provider \((.+)\)$/.exec(grantor ?? '');
    return provider ? t('rights.grantor.provider', { name: provider[1] }) : t('rights.grantor.administrator');
}

// What stands in the way of creating a program (no program yet), most
// blocking first; each says who acts. null when nothing does.
interface Blocker {
    tone: Tone;
    text: string;
    install?: string;
    /** alpha.127: the administrator's own sentence and the page that holds the action. */
    admin?: { text: string; to: string; label: TranslationKey };
    /** Someone else clears it (the administrator, a grantor, the server): the tab reads again by itself (6 Dec 2026). */
    others?: boolean;
}

function blockerOf(view: RuntimeAppsView, kind: RuntimeKindView, t: Translate): Blocker | null {
    // The kind's name (6 Dec 2026): the Python path no longer says "uploaded programs".
    const name = { kind: t(kind.kind === 'python' ? 'runtime.admin.kind.python' : 'runtime.admin.kind.program') };
    if (!view.has_site) return { tone: 'warning', text: t('runtime.block.noSite') };
    if (view.suspended) return { tone: 'warning', text: t('runtime.block.suspended'), others: true };
    // Installed before offered: the server's own Python with its venv module.
    // Why is said by the server's code, whole in the interface's language.
    if (kind.kind === 'python' && !kind.python?.ready) {
        // The install action only where installing is the cure.
        return { tone: 'warning', text: t('runtime.python.missing', { why: pythonWhy(kind.python?.code, t) }), others: true, ...(pythonInstallCures(kind.python?.code) ? { install: 'python' } : {}) };
    }
    if (kind.held) return { tone: 'warning', text: t('runtime.block.held', name), admin: { text: t('adminNext.runtime.held', name), to: CATALOG, label: 'adminNext.openCatalog' }, others: true };
    if (!kind.permission_granted) {
        return { tone: 'warning', text: t('runtime.block.notGranted', { ...name, grantor: grantorWords(kind.grantor, t) }), admin: { text: t('adminNext.runtime.notGranted', name), to: '/users', label: 'adminNext.openUsers' }, others: true };
    }
    if (!kind.offered) {
        const layer = kind.refused_by ?? 'administrator';
        const key = ('runtime.closed.' + layer) as TranslationKey;
        const said = t(key, { ...name, grantor: grantorWords(kind.grantor, t) });
        const administrator = layer === 'administrator' || said === key;
        return {
            tone: 'warning', text: said === key ? t('runtime.closed.administrator', name) : said, others: true,
            ...(administrator ? { admin: { text: t('adminNext.runtime.notOffered', name), to: CATALOG, label: 'adminNext.openCatalog' as TranslationKey } } : {}),
        };
    }
    if (!view.sandbox.known) return { tone: 'info', text: t('runtime.block.levelUnknown'), others: true };
    // The gaps are named in the risk summary below in words; never as codes here.
    if (view.sandbox.level === 'reduced' && (kind.accepted_level !== 'reduced' || view.sandbox.gaps.some((gap) => !kind.accepted_gaps.includes(gap)))) {
        return {
            tone: 'warning', text: t('runtime.block.sandboxReduced', name), others: true,
            admin: { text: t('adminNext.runtime.sandboxReduced', name), to: CATALOG, label: 'adminNext.openCatalog' },
        };
    }
    if (view.disk_full) return { tone: 'warning', text: t('runtime.block.diskFull') };
    return null;
}

// Where the program's files are uploaded: the domain (for the folder as the
// SFTP program sees it), the way to the part with the SFTP login, and whether
// the reader is the administrator (who alone reads paths on the server).
interface UploadPlace { domainId: number; goTo?: (place: Place) => void; isAdmin?: boolean }

// While a notice someone else clears is shown (the administrator offers the
// kind again, lifts a hold, installs Python; a grantor includes it), the tab
// reads again by itself at a slow fixed pace (6 Dec 2026, the lab's D1): reads
// only (never the health check), every 20 seconds, only while the tab is
// visible, and not while the 4-second read of a running operation or a
// starting program runs.
// Başkasının kaldıracağı bir uyarı görünürken sekme 20 saniyede bir yalnız
// okur; sekme gizliyken durur.
const SLOW_REREAD_MS = 20000;
const SLOW_REREAD_TIMERS = {
    setInterval: (callback: () => void, ms: number) => setInterval(callback, ms) as unknown as number,
    clearInterval: (id: number) => clearInterval(id),
};

function waitsOnOthers(view: RuntimeAppsView, kind: RuntimeKindView | undefined, offerNew: boolean, t: Translate): boolean {
    if (!kind || view.operation?.state === 'running' || view.app?.starting) return false;
    if (view.app) return view.app.states.some((code) => (RUNTIME_STATE_GUIDANCE[code]?.who ?? 'you') !== 'you');
    return offerNew && !!blockerOf(view, kind, t)?.others;
}

// What the words of a card are said with, read from one view: the tab's
// boxes from the view on screen, the progress window's ending from its last
// read (the same function, so both say the same).
// Bir kartın sözlerinin dayandığı bilgiler, tek görünümden.
function cardFacts(view: RuntimeAppsView, kind: RuntimeKindView, t: Translate) {
    const app = view.app;
    const python = kind.kind === 'python';
    const vars = {
        domain: view.domain, entry: app?.entry ?? '', port: app?.port ?? '', path: app?.health_path ?? '/', dir: python ? 'app/src' : 'app/bin',
        detail: app?.status?.entry_check?.detail ?? '', format: app?.status?.entry_check?.format ?? '',
        placeholder: '{port}', minor: kind.python?.minor ?? '',
        // The kind's name, for the words of a kind that is not offered.
        kind: t(python ? 'runtime.admin.kind.python' : 'runtime.admin.kind.program'),
    };
    const states = app ? app.states : [];
    return {
        python, vars, states,
        startClosed: states.some((other) => BLOCKS_START.includes(other)),
        // not_offered: the server-wide offer (refused at the administrator's layer
        // while the kind is not offered: stale or withdrawn) or the plan leaving
        // the kind out, whose grantor is named (see Guidance).
        grantor: !kind.offered && (kind.refused_by ?? 'administrator') === 'administrator' ? undefined : kind.grantor ?? '',
        // What the reduced sandbox lacks, in words (the gaps' own sentences).
        gaps: view.sandbox.gaps.map((gap) => sandboxGapText(gap, t, false)).join(' '),
    };
}

// A failed operation's sentence that is not a state's: the reason's own words
// (by its code), or "no further reason".
function reasonSentence(reason: string, vars: Record<string, string | number>, jit: JitContext | undefined, t: Translate): string {
    const key = ('runtime.reason.' + reason) as TranslationKey;
    // D-049: the operation's own refusal names who opens the right.
    const said = t(key, reason === 'jit_not_granted' ? { ...vars, grantor: grantorWords(jit?.grantor, t) } : vars);
    return said !== key ? said : t('runtime.reason.other');
}

const opWords = (op: RuntimeOperation, t: Translate) => ({
    kind: t(('runtime.op.kind.' + op.kind) as TranslationKey), step: t(('runtime.op.step.' + op.step) as TranslationKey),
});

const END_OF: Record<string, 'failed' | 'blocked' | 'unknown'> = { verified_failure: 'failed', prerequisite: 'blocked' };

// How the progress window ends for a failed operation or for a problem the
// program shows after a Start: the box's words as lines (one source), and the
// window's "Turn it on in Settings" where the box offers it.
// İlerleme penceresinin sonu: kutunun sözleri, satır satır.
function windowEnd(code: string, head: string, cls: string | undefined, view: RuntimeAppsView, kind: RuntimeKindView, t: Translate, admin: boolean, jit: JitContext): OperationEnd {
    const facts = cardFacts(view, kind, t);
    const visitors = visitorsText(code, view, t);
    const words = guideWords(code, facts.vars, t, { grantor: facts.grantor, startClosed: facts.startClosed, gaps: facts.gaps });
    const lines = words ? guideLines(words, t, admin, visitors) : [[reasonSentence(code, facts.vars, jit, t), visitors].filter(Boolean).join(' ')];
    const note = jitNoteText(code, !facts.python, jit, t);
    const fix = note && !jit.on && jit.granted && jit.turnOn ? { label: t('runtime.jit.turnOn'), run: jit.turnOn } : undefined;
    return { state: END_OF[cls ?? ''] ?? 'unknown', reason: [head, ...lines, note].filter(Boolean).join('\n'), fix };
}

/** What the program card asks of the tab while the progress window follows an action. */
interface CardOps {
    /** One read of the tab (no health check): the tab and its lists show it too. */
    read: () => Promise<Remote<RuntimeAppsView>>;
    /** The window follows: the tab's own polling pauses (one reader). */
    following: (on: boolean) => void;
    /** The ending of a failed operation, as the tab's box says it. */
    end: (op: RuntimeOperation, view: RuntimeAppsView) => OperationEnd;
    /** The ending of a problem the program shows after a Start or Restart. */
    stateEnd: (code: string, view: RuntimeAppsView) => OperationEnd;
}

function Body({ view, base, after, offerNew, deployRefused, notServing, upload, reread, following = false, setFollowing }: {
    view: RuntimeAppsView; base: string; after: After; offerNew: boolean; deployRefused: boolean; notServing: boolean; upload: UploadPlace;
    reread?: () => Promise<Remote<RuntimeAppsView>>; following?: boolean; setFollowing?: (on: boolean) => void;
}) {
    const { t } = useI18n();
    const kinds = view.kinds.filter((k) => k.implemented);
    const app = view.app;
    // Before an app exists the person chooses what runs here; an offered
    // kind is chosen first.
    const [choice, setChoice] = useState(() => (kinds.find((k) => k.offered) ?? kinds[0])?.kind ?? 'program');
    // D-049: each press of the "Turn it on in Settings" action opens the
    // program's Settings with the "compiles code while it runs" box ticked as
    // an unsaved change; nothing is saved or deployed by the press.
    const [jitAsk, setJitAsk] = useState(0);
    const waits = !!reread && !following && waitsOnOthers(view, kinds.find((k) => k.kind === (app ? app.kind : choice)) ?? kinds[0], offerNew, t);
    useEffect(() => {
        if (!waits || !reread) return;
        return startVisibleReads(reread, SLOW_REREAD_MS, SLOW_REREAD_TIMERS);
    }, [waits, reread]);
    // Nothing to manage here and nothing may be created: no form whose press would fail.
    if (!app && !offerNew) return null;
    const kind = kinds.find((k) => k.kind === (app ? app.kind : choice)) ?? kinds[0];
    if (!kind) return <Notice tone="info">{t('runtime.kindUnavailable')}</Notice>;
    const blocker = app ? null : blockerOf(view, kind, t);
    const { python, vars, states, startClosed, grantor: planGrantor, gaps: gapWords } = cardFacts(view, kind, t);
    const jit: JitContext = { on: !!app?.jit, applied: app?.jit_applied, granted: !!kind.jit_granted, grantor: kind.jit_grantor, turnOn: () => setJitAsk((n) => n + 1) };
    // B (6 Dec 2026): when the last operation failed for a reason the program's
    // state also names, ONE box says it: the operation's (what stopped, at
    // which step) with the state's words; the state's own box is not repeated.
    const op = view.operation;
    const merged = op?.state === 'failed' && op.reason && states.includes(op.reason) ? op.reason : '';
    const ops: CardOps | undefined = reread && setFollowing ? {
        read: reread,
        following: setFollowing,
        end: (failed, read) => windowEnd(failed.reason ?? '', t(('runtime.op.failed.' + (failed.class || 'unknown')) as TranslationKey, opWords(failed, t)),
            failed.class, read, kind, t, !!upload.isAdmin, jit),
        stateEnd: (code, read) => windowEnd(code, '', RUNTIME_STATE_GUIDANCE[code]?.class ?? 'verified_failure', read, kind, t, !!upload.isAdmin, jit),
    } : undefined;
    return (
        <div className="space-y-4">
            {/* 5 Dec 2026: just started and not listening yet is not a problem:
                a calm line, no "who acts"; the tab reads again by itself. */}
            {app?.starting && (
                <Notice tone="info">
                    <span className="flex items-start gap-2" role="status" data-runtime-starting="">
                        <Loader2 className="mt-0.5 h-4 w-4 shrink-0 animate-spin" />
                        {t('runtime.starting')}
                    </span>
                </Notice>
            )}
            {states.some((code) => code !== merged) && (
                <div className="space-y-2" data-runtime-states="">
                    {states.filter((code) => code !== merged).map((code) => (
                        <StateNotice key={code} code={code} vars={vars} program={!python} jit={jit} grantor={planGrantor} startClosed={startClosed} gaps={gapWords} visitors={visitorsText(code, view, t)} />
                    ))}
                </div>
            )}
            {blocker && <Notice tone={blocker.tone}>{blocker.admin
                ? <AdminInstallLink to={blocker.admin.to} label={t(blocker.admin.label)} admin={blocker.admin.text} fallback={blocker.text} />
                : <>{blocker.text}{blocker.install && <>{' '}<AdminInstallLink component={blocker.install} /></>}</>}</Notice>}
            {!app && !blocker && !view.certificate && <Notice tone="info">{t('runtime.block.noCertificate', { domain: view.domain })}</Notice>}
            {/* The JIT sentence once: in the one box of the failure (the state's own box is not drawn for it). */}
            {op && <OperationLine op={op} vars={vars} program={!python} jit={jit} facts={{ grantor: planGrantor, startClosed, gaps: gapWords }}
                visitors={visitorsText(op.reason ?? '', view, t)} admin={!!upload.isAdmin} />}
            {!app && kinds.length > 1 && (
                <fieldset className="space-y-1 text-sm" data-runtime-kind-choice="">
                    <legend className="mb-1 font-medium text-fg">{t('runtime.kind.choose')}</legend>
                    {kinds.map((k) => (
                        <label key={k.kind} className="flex items-start gap-2 text-fg">
                            <input type="radio" name="runtime-kind" className="mt-0.5 h-4 w-4 accent-primary" checked={kind.kind === k.kind} onChange={() => setChoice(k.kind)} />
                            {t(('runtime.kind.' + k.kind) as TranslationKey)}
                        </label>
                    ))}
                </fieldset>
            )}
            {python && kind.python?.ready && (
                <p className="text-sm text-fg-muted">
                    {t('runtime.python.version', { minor: kind.python.minor ?? '' })}{' '}
                    {t(kind.python.source_builds ? 'runtime.python.sourceBuilds' : 'runtime.python.wheelsOnly', { minor: kind.python.minor ?? '' })}
                </p>
            )}
            {app ? (
                <AppCard view={view} app={app} kind={kind} base={base} after={after} deployRefused={deployRefused} notServing={notServing} upload={upload} jitAsk={jitAsk} jit={jit} ops={ops} />
            ) : !blocker ? (
                <div className="space-y-3 rounded-xl border border-border bg-surface p-4">
                    <div className="font-semibold text-fg">{t(python ? 'runtime.python.create' : 'runtime.create.title')}</div>
                    <UploadHelp vars={vars} folder="" python={python} upload={upload} jit={jit} />
                    <SettingsForm key={kind.kind} base={base} mode="create" kind={kind} after={after} />
                </div>
            ) : null}
            <details className="rounded-xl border border-border bg-surface p-4" open={!app}>
                <summary className="cursor-pointer text-sm font-medium text-primary">{t('runtime.risk.title')}</summary>
                <div className="mt-3"><RuntimeAppRisk risk={kind.risk} limits={kind.limits} sandbox={view.sandbox} /></div>
            </details>
        </div>
    );
}

// The folder as the site's SFTP program sees it (13 Dec 2026,
// docs/FILE-ACCESS-VIEW.md). An SFTP session starts in the site's own folder,
// the start folder the Files section's FTP, SFTP and SSH part shows, read from
// the same answer (what the server has: "/<domain>" in the account's own
// root, the site's number where the account keeps the earlier layout); app/
// lies there next to public_html, which the File manager's top level is.
// Until the start folder is known the folder is said relative to it, which is
// where every SFTP session starts.
// SFTP programının gördüğü klasör: oturum sitenin klasöründe açılır; adı
// erişim bölümünün gösterdiği başlangıç klasörüdür.
const sftpFolderOf = (start: string, dir: string) => (start ? `${start}/${dir}` : dir);

const decodeStartFolder = (raw: unknown): string => {
    const connection = (raw as { connection?: { start_dir?: unknown } } | null)?.connection;
    if (!connection || typeof connection.start_dir !== 'string') throw new Error('shape');
    return connection.start_dir;
};

// The start folder, read once per domain from the access answer.
function useStartFolder(domainId: number): string {
    const [start, setStart] = useState('');
    useEffect(() => {
        let live = true;
        void readRemote(`/api/v1/domains/${domainId}/access`, decodeStartFolder).then((read) => {
            if (live && read.state === 'known') setStart(read.value);
        });
        return () => { live = false; };
    }, [domainId]);
    return start;
}

// How the files go up (5 Dec 2026, owner: "açık seçik user friendly"): over
// SFTP or SSH into the app folder next to public_html, never through the File
// manager, whose top level is public_html; how a database is set up; and for
// an uploaded program, the runtimes that compile while they run: the setting
// where the right is granted, otherwise the permission and who includes it
// (never a box the person cannot see), then --jitless and a Node.js site.
// Dosyalar SFTP ya da SSH ile public_html'in yanındaki app klasörüne gider.
// titled: false where the part that opens it already carries the title (the
// card's "How to upload" part), so the title is not said twice.
function UploadHelp({ vars, folder, python, upload, jit, titled = true }: { vars: Record<string, string | number>; folder: string; python: boolean; upload: UploadPlace; jit?: JitContext; titled?: boolean }) {
    const { t } = useI18n();
    const prefix = python ? 'runtime.upload.python.' : 'runtime.upload.';
    const dir = String(vars.dir || (python ? 'app/src' : 'app/bin'));
    const sftpFolder = sftpFolderOf(useStartFolder(upload.domainId), dir);
    return (
        <div className="space-y-2 text-sm text-fg-muted">
            {titled && <div className="font-medium text-fg">{t(python ? 'runtime.upload.python.title' : 'runtime.upload.title')}</div>}
            <ol className="list-decimal space-y-1 pl-5">
                {[1, 2, 3, 4, 5].map((n) => <li key={n}>{t((prefix + 'step' + n) as TranslationKey, vars)}</li>)}
            </ol>
            <div data-runtime-sftp-folder={sftpFolder}>
                <CopyCommand command={sftpFolder} label={t('runtime.upload.sftpFolder')} />
            </div>
            {upload.goTo && (
                <button type="button" className="text-sm font-medium text-primary underline underline-offset-4" data-runtime-open-access=""
                    onClick={() => upload.goTo?.({ section: 'files', part: 'access' })}>
                    {t('runtime.upload.openAccess')}
                </button>
            )}
            {folder && upload.isAdmin && <p className="text-xs text-fg-subtle" data-runtime-host-folder="">{t('runtime.upload.folder', { folder })}</p>}
            <Notice tone="warning"><span data-runtime-not-public="">{t('runtime.upload.notPublic')}</span></Notice>
            {/* D-049: the setting's sentence where the right is granted or the program's own record has the setting on
                (a program that runs with it keeps running: "stops at start here" would be untrue); otherwise the permission. */}
            {!python && (jit?.granted || jit?.on
                ? <p data-runtime-jit="">{t('runtime.upload.jit')}</p>
                : <p data-runtime-jit="" data-runtime-jit-ask="">{t('runtime.upload.jitAsk', { grantor: grantorWords(jit?.grantor, t) })}</p>)}
            <p data-runtime-database="">{t('runtime.upload.database')}</p>
        </div>
    );
}

// The labels of what is not our sentence (C, 6 Dec 2026): the system's own
// message (the administrator's only: it names paths and units), pip's own
// lines, or a reason this screen does not know, said as the server's.
const OUTPUT_LABEL: Record<string, TranslationKey> = { system: 'runtime.out.system', tool: 'runtime.out.tool', server: 'runtime.serverSaid' };

// The running operation (one line that moves), or the failed one: ONE box
// with what stopped and at which step, the reason, who acts, the next step,
// how work resumes and what the site's visitors get now; our sentence is
// worded by its code, never shown in English (the server's message is not
// drawn), and what is not ours is labelled as what it is.
function OperationLine({ op, vars, program, jit, facts = {}, visitors = '', admin = false }: {
    op: RuntimeOperation; vars: Record<string, string | number>; program: boolean; jit?: JitContext; facts?: GuideFacts; visitors?: string; admin?: boolean;
}) {
    const { t } = useI18n();
    const said = opWords(op, t);
    if (op.state === 'running') {
        return (
            <Notice tone="info">
                <span className="flex items-start gap-2">
                    <Loader2 className="mt-0.5 h-4 w-4 shrink-0 animate-spin" />
                    {t('runtime.op.running', said)}
                </span>
            </Notice>
        );
    }
    if (op.state !== 'failed') return null;
    const reason = op.reason ?? '';
    // A refused requirements line: the file, the line and why, in the
    // person's language; the line itself as the server read it.
    const refused = reason === 'requirements_refused' ? parseRequirementsRefusal(op.message) : null;
    const output = !refused && op.output && op.output_from && (op.output_from !== 'system' || admin) ? op.output : '';
    return (
        <Notice tone={toneOf(op.class)}>
            <p className="font-medium" data-runtime-op-failed="">{t(('runtime.op.failed.' + (op.class || 'unknown')) as TranslationKey, said)}</p>
            <div className="mt-1">
                {RUNTIME_STATE_GUIDANCE[reason] ? <Guidance code={reason} vars={vars} {...facts} visitors={visitors} />
                    : <p>{reasonSentence(reason, vars, jit, t)}{visitors && <span data-runtime-visitors="">{' ' + visitors}</span>}</p>}
                <JitNote code={reason} program={program} jit={jit} />
            </div>
            {refused && (
                <>
                    <p className="mt-1 font-medium" data-runtime-req-line="">
                        {t('runtime.req.line', { file: refused.file, line: refused.line, why: t(('runtime.req.' + refused.code) as TranslationKey) })}
                    </p>
                    <p className="mt-1 text-xs opacity-80">{t('runtime.req.text', { message: refused.text })}</p>
                </>
            )}
            {output && <p className="mt-1 text-xs opacity-80" data-runtime-output={op.output_from}>{t(OUTPUT_LABEL[op.output_from ?? ''] ?? 'runtime.serverSaid', { message: output })}</p>}
        </Notice>
    );
}

// States that keep a deploy from being accepted (the server's gate of new use,
// refuseRuntimeNewUse), and the fewer that keep a start or a restart from
// being accepted (its runtimeStartRefusal: a hold, a suspension, a sandbox
// level not accepted). A closed offer and a full disk close new use only:
// what runs keeps running and a deployed program can be started (D-042,
// D-049; the lab of 6 Dec 2026). Start and Restart are disabled exactly where
// the server refuses them. Deploy is disabled for these states and a missing
// certificate; where the card leaves it open (the setting "compiles code
// while it runs" with its right closed, a Python app moved to a new Python,
// an app installed on the domain) the server answers the press with its
// reason. Settings' Save is not disabled by any of these states (a closed
// offer and a full disk among them); the server answers it the same way.
const BLOCKS_NEW_USE = ['suspended', 'held', 'not_offered', 'sandbox_reduced', 'disk_full'];
const BLOCKS_START = ['suspended', 'held', 'sandbox_reduced'];

// The steps of each action, as the server names them (runtime_apps_run.go;
// runtime.op.step.<id>). A Start or Restart is one request, then the wait
// until the program answers on its port.
const DEPLOY_STEPS = ['validate', 'render', 'restart', 'proof', 'health', 'publish'] as const;
const PYTHON_DEPLOY_STEPS = ['validate', 'build', 'render', 'restart', 'proof', 'health', 'publish'] as const;
const REMOVE_STEPS = ['unpublish', 'remove'] as const;
const START_STEPS = ['restart', 'listen'] as const;
const STOP_STEPS = ['stop'] as const;
// What a program shows after a Start when it did not come up.
const STARTED_PROBLEMS = ['restart_loop', 'oom', 'listens_elsewhere', 'port_taken', 'not_listening'];
/** The window's pace of reads, its patience with a server that does not answer, and the longest wait for a start (the server's own is 2 minutes). Exported for the mounted tests. */
export const RUNTIME_FOLLOW = { everyMs: 2500, unreadMs: 60000, startMs: 150000 };

function AppCard({ view, app, kind, base, after, deployRefused, notServing, upload, jitAsk = 0, jit, ops }: {
    view: RuntimeAppsView; app: RuntimeApp; kind: RuntimeKindView; base: string; after: After; deployRefused: boolean; notServing: boolean; upload: UploadPlace;
    jitAsk?: number; jit?: JitContext; ops?: CardOps;
}) {
    const { t, locale } = useI18n();
    const busy = view.operation?.state === 'running';
    const [acting, setActing] = useState('');
    const [deployID, setDeployID] = useState(newOperationID);
    const [logs, setLogs] = useState<string[] | null>(null);
    const [logsFailure, setLogsFailure] = useState<ApiError | null>(null);
    const [editing, setEditing] = useState(false);
    // D-049: "Turn it on in Settings" opens Settings, where the form ticks the
    // box as an unsaved change. Only that press does: Settings opened again
    // later starts from the saved values.
    const [jitTick, setJitTick] = useState(0);
    useEffect(() => {
        if (jitAsk > 0) {
            setEditing(true);
            setJitTick(jitAsk);
        }
    }, [jitAsk]);
    const closeEditing = () => {
        setEditing(false);
        setJitTick(0);
    };
    const [envOpen, setEnvOpen] = useState(false);
    const [removeID, setRemoveID] = useState(newOperationID);
    // D-049: the record has the setting on and the right is not granted (the
    // provider narrowed the plan): a Deploy is refused, a running program runs on.
    const jitClosed = !app.python && app.jit && !kind.jit_granted;

    const deployBlocked = app.states.some((code) => BLOCKS_NEW_USE.includes(code)) || !view.certificate;
    const startClosed = app.states.some((code) => BLOCKS_START.includes(code));
    const startBlocked = startClosed || !app.deployed;
    const status = app.status;
    const active = status?.unit.active;

    // A (6 Dec 2026, the owner's firm order of 6 Nov): Deploy, Deploy again,
    // Start, Stop, Restart and Remove run inside the product's own locked
    // progress window with the operation's real steps as the server reports
    // them, and end with "Completed" or the failure's words (the tab's box,
    // one source). Nothing is asked first where nothing needs asking
    // (followOperation). The window only reads; the action is sent once: a
    // press while one runs does nothing (`pressed`, the disabled buttons, and
    // the host, which refuses a second window). An operation someone else
    // started, or one found after a reload, is the tab's moving line as
    // before, never a window on this screen.
    // Eylemler ürünün kilitli ilerleme penceresinde çalışır; pencere yalnız
    // okur, eylem bir kez gönderilir.
    const pressed = useRef(false);
    const stepLabel = (id: string) => {
        const said = t(('runtime.op.step.' + id) as TranslationKey);
        return said.charAt(0).toLocaleUpperCase(locale) + said.slice(1);
    };
    const stepsOf = (ids: readonly string[], at: string, ended: 'done' | 'failed' | null, since: number): OperationStep[] => {
        const index = ids.indexOf(at);
        return ids.map((id, n) => ({
            id, label: stepLabel(id),
            state: ended === 'done' || n < index ? 'done' : n === index ? (ended ?? 'running') : 'pending',
            since: n === index ? since : undefined,
        }));
    };
    // The answer of a press that was refused, or lost: the tab says it (its
    // refusal banner, or "the answer was lost"), and so does the window.
    const unanswered = async (res: Response | null): Promise<OperationEnd> => {
        const copy = res?.clone();
        await after(res);
        if (!res || !copy) return { state: 'unknown', reason: t('common.resultUnknown') };
        return { state: res.status >= 500 ? 'failed' : 'blocked', reason: apiErrorText(await readApiError(copy), t) };
    };
    // Follows a deploy or a removal on the server by reading the tab (every
    // few seconds) until it ends.
    const follow = async (reader: CardOps, opID: string, ids: readonly string[], report: OperationReport): Promise<OperationEnd> => {
        let at = ids[0];
        let since = Date.now();
        let unread: number | null = null;
        report.steps(stepsOf(ids, at, null, since));
        for (;;) {
            await new Promise((resolve) => setTimeout(resolve, RUNTIME_FOLLOW.everyMs));
            const read = await reader.read();
            if (read.state !== 'known') {
                unread ??= Date.now();
                if (Date.now() - unread > RUNTIME_FOLLOW.unreadMs) return { state: 'unknown', reason: t('common.resultUnknown') };
                continue;
            }
            unread = null;
            const now = read.value.operation;
            // A removal that finished took the program and its record away.
            if (!read.value.app && ids === REMOVE_STEPS) {
                report.steps(stepsOf(ids, at, 'done', since));
                return { state: 'done' };
            }
            if (!now || now.id !== opID) return { state: 'unknown', reason: t('common.resultUnknown') };
            if (now.step !== at && ids.includes(now.step)) {
                at = now.step;
                since = Date.now();
            }
            if (now.state === 'running') {
                report.steps(stepsOf(ids, at, null, since));
                continue;
            }
            report.steps(stepsOf(ids, at, now.state === 'succeeded' ? 'done' : 'failed', since));
            return now.state === 'succeeded' ? { state: 'done' } : reader.end(now, read.value);
        }
    };
    // After a Start or Restart: the program is read until it is no longer
    // starting; then a problem it shows ends the window with its words.
    const settle = async (reader: CardOps, report: OperationReport): Promise<OperationEnd> => {
        const since = Date.now();
        report.steps(stepsOf(START_STEPS, 'listen', null, since));
        for (;;) {
            const read = await reader.read();
            const shownApp = read.state === 'known' ? read.value.app : null;
            if (read.state === 'known' && shownApp && !shownApp.starting) {
                const problem = shownApp.states.find((code) => STARTED_PROBLEMS.includes(code))
                    ?? (shownApp.status && !shownApp.status.unit.active ? 'start_failed' : '');
                report.steps(stepsOf(START_STEPS, 'listen', problem ? 'failed' : shownApp.status_unknown ? null : 'done', since));
                if (problem) return reader.stateEnd(problem, read.value);
                return shownApp.status_unknown ? { state: 'unknown', reason: t('runtime.state.agent_unreachable') } : { state: 'done' };
            }
            if (Date.now() - since > RUNTIME_FOLLOW.startMs) return { state: 'unknown', reason: t('common.resultUnknown') };
            await new Promise((resolve) => setTimeout(resolve, RUNTIME_FOLLOW.everyMs));
        }
    };
    // One press, one window: the action runs inside it.
    const inWindow = (name: string, title: string, run: (report: OperationReport, reader: CardOps) => Promise<OperationEnd>) => {
        if (pressed.current || !ops) return;
        pressed.current = true;
        const reader = ops;
        void followOperation({
            progressTitle: `${title} · ${view.domain}`,
            action: async (report) => {
                setActing(name);
                reader.following(true);
                try {
                    return await run(report, reader);
                } finally {
                    reader.following(false);
                    setActing('');
                    pressed.current = false;
                }
            },
        }).then((shown) => { if (!shown) pressed.current = false; });
    };
    const control = (action: 'start' | 'stop' | 'restart') => inWindow(action, t(('runtime.' + action) as TranslationKey), async (report, reader) => {
        const ids = action === 'stop' ? STOP_STEPS : START_STEPS;
        report.steps(stepsOf(ids, ids[0], null, Date.now()));
        const res = await sendJSON(base + '/control', 'POST', { action });
        if (!res || !res.ok) {
            report.steps(stepsOf(ids, ids[0], 'failed', Date.now()));
            return unanswered(res);
        }
        await after(res);
        if (action !== 'stop') return settle(reader, report);
        report.steps(stepsOf(ids, ids[0], 'done', Date.now()));
        // Stopping an app that was never deployed changes nothing: say why
        // and what starts it, instead of a bare "Completed".
        return { state: 'done', message: app.deployed ? undefined : t('runtime.stopNotDeployed') };
    });
    const deploy = () => inWindow('deploy', t(app.deployed ? 'runtime.redeploy' : 'runtime.deploy'), async (report, reader) => {
        const ids = app.python ? PYTHON_DEPLOY_STEPS : DEPLOY_STEPS;
        const id = deployID;
        report.steps(stepsOf(ids, ids[0], null, Date.now()));
        const res = await sendJSON(base + '/deploy', 'POST', { operation_id: deployID });
        // A lost answer keeps the identity: pressing again is answered with
        // the same operation. Any answer that arrived ends this identity.
        if (res) setDeployID(newOperationID());
        if (res?.ok) return follow(reader, id, ids, report);
        const end = await unanswered(res);
        // The answer was lost, but the server may have started it: the
        // window follows that same operation (read, never sent again).
        const read = res ? null : await reader.read();
        return read?.state === 'known' && read.value.operation?.id === id ? follow(reader, id, ids, report) : end;
    });
    // Removing the program asks in the product's own confirmation (alpha.132;
    // it was a dialogue of its own): what stays, the heavier choice of
    // deleting the app folder too, and for that choice the domain typed out.
    // A lost answer keeps the identity, so asking again is the same removal;
    // any answer that arrived ends it, as for a deploy.
    // Programı kaldırmak ürünün kendi onay penceresinde sorulur; klasörü de
    // silmek için alan adı yazılır.
    const remove = () => void confirmAction({
        title: t('runtime.remove.title', { domain: view.domain }),
        message: t('runtime.remove.keep'),
        tone: 'danger',
        confirmLabel: t('runtime.remove'),
        option: {
            label: t('runtime.remove.files'),
            typedName: { value: view.domain, label: t('runtime.remove.confirm', { domain: view.domain }), ignoreCase: true },
        },
        // Since 6 Dec 2026 the window follows the removal's steps on the server
        // until it ends, as for a deploy.
        action: async (report, answer): Promise<OperationEnd | void> => {
            const id = removeID;
            const reader = ops;
            if (reader) {
                reader.following(true);
                report.steps(stepsOf(REMOVE_STEPS, REMOVE_STEPS[0], null, Date.now()));
            }
            try {
                const res = await sendJSON(base + '/remove', 'POST', { operation_id: removeID, remove_files: answer.option, confirm_domain: answer.option ? answer.typed.trim() : '' });
                if (res) setRemoveID(newOperationID());
                if (!reader) {
                    await after(res);
                    return;
                }
                if (res?.ok) return await follow(reader, id, REMOVE_STEPS, report);
                const end = await unanswered(res);
                const read = res ? null : await reader.read();
                return read?.state === 'known' && read.value.operation?.id === id ? await follow(reader, id, REMOVE_STEPS, report) : end;
            } finally {
                reader?.following(false);
            }
        },
    });
    const readLogs = async () => {
        setActing('logs');
        setLogsFailure(null);
        const read = await readRemote(`${base}/logs?lines=200`, decodeLogLines);
        setActing('');
        if (read.state === 'known') setLogs(read.value);
        else setLogsFailure(read.reason);
    };

    const stateKey = app.status_unknown ? 'runtime.app.state.unknown' : ('runtime.app.state.' + app.state) as TranslationKey;
    return (
        <div className="space-y-3 rounded-xl border border-border bg-surface p-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <div className="break-all font-semibold text-fg">{app.python ? t('runtime.python.app', { callable: app.python.callable }) : t('runtime.app.entry', { entry: app.entry })}</div>
                    <div className="text-sm text-fg-muted">
                        {t(stateKey)}
                        {status?.memory_mb ? ' · ' + t('runtime.app.memory', { mb: status.memory_mb }) : ''}
                        {status?.restarts ? ' · ' + t('runtime.app.restarts', { count: status.restarts }) : ''}
                    </div>
                </div>
                {app.deployed && active && status?.serving && !notServing && (
                    <a href={app.url} target="_blank" rel="noopener noreferrer"
                        className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface px-3 py-1.5 text-sm font-medium text-fg hover:bg-surface-2">
                        <ExternalLink className="h-4 w-4" />{t('runtime.app.open')}
                    </a>
                )}
            </div>
            <dl className="grid gap-x-4 gap-y-1 text-sm sm:grid-cols-[auto_1fr]">
                <dt className="text-fg-subtle">{t('runtime.app.portLabel')}</dt>
                <dd className="text-fg">{t('runtime.app.port', { port: app.port })}</dd>
                {app.python ? (
                    <>
                        <dt className="text-fg-subtle">{t('runtime.python.server')}</dt>
                        <dd className="text-fg">{t(('runtime.python.server.' + app.python.server) as TranslationKey)} · {t('runtime.python.workersCount', { count: app.python.workers })}</dd>
                    </>
                ) : (
                    <>
                        <dt className="text-fg-subtle">{t('runtime.args')}</dt>
                        <dd className="break-all font-mono text-xs text-fg">{app.args.length ? app.args.join(' ') : t('runtime.app.noArgs')}</dd>
                        {/* D-049: the setting's state, and while the running unit differs from it, when it applies; the
                            server owner's own restriction is said as such (a deploy does not change it); and before a
                            Deploy that would stop a running program that needs the setting, the warning and the one action.
                            With the setting on and the right not granted, a Deploy is refused (jit_not_granted), so the card
                            says that and who acts, never "Applies at the next Deploy", whatever the loaded value. */}
                        <dt className="text-fg-subtle">{t('runtime.jit.summary')}</dt>
                        <dd className="text-fg" data-runtime-jit-summary={app.jit ? 'on' : 'off'}>
                            {t(app.jit ? 'runtime.jit.on' : 'runtime.jit.off')}
                            {app.jit_applied === 'no' && !jitClosed && <span className="text-warning" data-runtime-jit-pending="">{' · ' + t('runtime.jit.pending')}</span>}
                            {jitClosed && <p className="mt-1 text-xs text-warning" data-runtime-jit-closed="">{t('runtime.jit.notGranted', { grantor: grantorWords(kind.jit_grantor, t) })}</p>}
                            {app.jit && app.jit_applied === 'owner' && <p className="mt-1 text-xs text-warning" data-runtime-jit-owner="">{t('runtime.jit.owner')}</p>}
                            {!app.jit && app.jit_applied === 'no' && (
                                <div className="mt-1 space-y-1 text-xs text-warning" data-runtime-jit-stops="">
                                    <p>{t('runtime.jit.clearing')}</p>
                                    <JitAction jit={jit} />
                                </div>
                            )}
                            {/* The other way round: the owner's own setting turned the restriction off, so a Deploy with the
                                setting off would stop the program at its proof, not apply. Display only. */}
                            {!app.jit && app.jit_applied === 'owner_off' && (
                                <div className="mt-1 space-y-1 text-xs text-warning" data-runtime-jit-owner-off="">
                                    <p>{t('runtime.jit.ownerOff')}</p>
                                    {/* Turning this setting on is offered only where the right is granted; otherwise the grantor is named. */}
                                    {jit?.granted && jit.turnOn ? (
                                        <>
                                            <p>{t('runtime.jit.ownerOffTurnOn')}</p>
                                            <JitAction jit={jit} />
                                        </>
                                    ) : <p data-runtime-jit-grantor="">{t('runtime.jit.ownerOffAsk', { grantor: grantorWords(jit?.grantor, t) })}</p>}
                                </div>
                            )}
                        </dd>
                    </>
                )}
                <dt className="text-fg-subtle">{t('runtime.health')}</dt>
                <dd className="text-fg">
                    {app.health_path}
                    {status?.health.checked && (status.health.ok
                        ? ' · ' + t('runtime.app.healthOk', { status: status.health.status ?? '' })
                        : ' · ' + t('runtime.app.healthBad', { status: status.health.status ?? '—' }))}
                </dd>
            </dl>
            {!app.deployed && !deployRefused && <Notice tone="info">{t(app.python ? 'runtime.python.notDeployed' : 'runtime.app.notDeployed')}</Notice>}
            <div className="flex flex-wrap gap-2">
                {!deployRefused && (
                    <Button variant="primary" icon={Rocket} loading={acting === 'deploy'} disabled={busy || !!acting || deployBlocked} onClick={() => void deploy()}>
                        {t(app.deployed ? 'runtime.redeploy' : 'runtime.deploy')}
                    </Button>
                )}
                {app.deployed && active !== true && (
                    <Button icon={Play} loading={acting === 'start'} disabled={busy || !!acting || startBlocked} onClick={() => void control('start')}>{t('runtime.start')}</Button>
                )}
                {app.deployed && active !== false && (
                    <>
                        <Button icon={Square} loading={acting === 'stop'} disabled={busy || !!acting} onClick={() => void control('stop')}>{t('runtime.stop')}</Button>
                        <Button icon={RotateCw} loading={acting === 'restart'} disabled={busy || !!acting || startBlocked} onClick={() => void control('restart')}>{t('runtime.restart')}</Button>
                    </>
                )}
                <Button icon={ScrollText} loading={acting === 'logs'} disabled={!!acting} onClick={() => void readLogs()}>{t('runtime.logs')}</Button>
                <Button icon={KeyRound} disabled={busy || !!acting} onClick={() => setEnvOpen(true)}>{t('runtime.env')}</Button>
                <Button icon={Settings2} disabled={busy || !!acting} onClick={() => (editing ? void confirmLeaveIfDirty().then((close) => close && closeEditing()) : setEditing(true))}>{t('runtime.settings.edit')}</Button>
                <Button variant="danger" icon={Trash2} disabled={busy || !!acting} onClick={remove}>{t('runtime.remove')}</Button>
            </div>
            {deployBlocked && !busy && !deployRefused && <p className="text-xs text-fg-subtle" data-runtime-deploy-blocked="">{t(startClosed ? 'runtime.deployBlocked' : 'runtime.deployBlocked.deploy')}</p>}
            {editing && (
                <div className="rounded-lg border border-border bg-surface-2 p-3">
                    <SettingsForm base={base} mode="edit" kind={kind} app={app} after={after} onDone={closeEditing} focusJit={jitTick} />
                </div>
            )}
            <details className="text-sm" open={!app.deployed}>
                <summary className="cursor-pointer text-primary">{t(app.python ? 'runtime.upload.python.title' : 'runtime.upload.title')}</summary>
                <div className="mt-2">
                    <UploadHelp vars={{ dir: app.upload_dir, port: app.port, placeholder: '{port}' }} folder={app.folder} python={!!app.python} upload={upload} jit={jit} titled={false} />
                </div>
            </details>
            <p className="text-xs text-fg-subtle" data-runtime-independent="">{upload.isAdmin
                ? t('runtime.independent', { unit: app.unit, folder: app.folder })
                : t('runtime.independent.customer')}</p>
            <ErrorBanner error={logsFailure} />
            {logs && (
                <div>
                    <div className="mb-1 text-xs font-medium text-fg-muted">{t('runtime.logs.title')}</div>
                    <pre className="max-h-80 overflow-auto rounded-lg border border-border bg-surface-2 p-3 text-xs text-fg">{logs.length ? logs.join('\n') : t('runtime.logs.empty')}</pre>
                </div>
            )}
            {envOpen && <EnvDialog app={app} base={base} after={after} onClose={() => setEnvOpen(false)} />}
        </div>
    );
}

// The program's settings as the form holds them, every value as typed.
interface SettingsValues { entry: string; argsText: string; health: string; server: 'wsgi' | 'asgi'; workers: string; jit: boolean }

const settingsOf = (app: RuntimeApp | undefined, most: number): SettingsValues => ({
    entry: app?.python?.callable ?? app?.entry ?? '',
    argsText: (app?.args ?? []).join('\n'),
    health: app?.health_path ?? '/',
    server: app?.python?.server ?? 'wsgi',
    workers: String(app?.python?.workers ?? Math.min(2, most)),
    jit: !!app?.jit,
});

// Creating a program is an action (its button names it). Editing one is a
// settings form (alpha.132): a draft over the program last read, saved only
// with the save bar's Save; Discard puts the saved settings back.
// Program oluşturmak bir eylemdir; düzenlemek Kaydet ile kaydedilen bir ayar formudur.
function SettingsForm({ base, mode, kind, app, after, onDone, focusJit = 0 }: {
    base: string; mode: 'create' | 'edit'; kind: RuntimeKindView; app?: RuntimeApp; after: After; onDone?: () => void; focusJit?: number;
}) {
    const { t } = useI18n();
    const say = useSaveWords();
    const python = kind.kind === 'python';
    const most = kind.python?.max_workers ?? maxWorkers(kind.limits.memory_mb);
    const [created, setCreated] = useState<SettingsValues>(() => settingsOf(undefined, most));
    const known = useMemo(() => (mode === 'edit' && app ? settingsOf(app, most) : null), [mode, app, most]);
    const draft = useDraft(known);
    const values = mode === 'edit' ? draft.values ?? known ?? created : created;
    const set = <K extends keyof SettingsValues>(field: K, value: SettingsValues[K]) => {
        if (mode === 'edit') draft.set(field, value);
        else setCreated((current) => ({ ...current, [field]: value }));
    };
    const { entry, argsText, health, server, workers, jit } = values;
    const [busy, setBusy] = useState(false);
    // D-049: the program kind's "compiles code while it runs" box, shown where
    // the right is granted, and also where the program already has it on so
    // the person can clear it (turning it on then waits for the right).
    const jitGranted = !!kind.jit_granted;
    const jitShown = !python && (jitGranted || !!app?.jit);
    const jitBox = useRef<HTMLInputElement | null>(null);
    // A box no longer shown holds no change (6 Dec 2026, the lab's D5): after
    // a save refused because the right closed meanwhile, the program is read
    // again and the box is gone, so a change the person can neither see nor
    // undo is not counted; the draft goes back to what is stored for it. The
    // refusal's words stay at the top of the tab.
    const takeDraft = draft.take;
    const jitHidden = mode === 'edit' && !jitShown && draft.isChanged('jit');
    useEffect(() => {
        if (jitHidden) takeDraft('jit');
    }, [jitHidden, takeDraft]);
    // "Turn it on in Settings": the box is ticked as an unsaved change (marked
    // as changed, Save lit) and brought into view; the person presses Save,
    // then Deploy. Nothing is saved here.
    // Each press is handled once (a later refresh does not tick it again).
    const setDraft = draft.set;
    const resetDraft = draft.reset;
    const jitHandled = useRef(0);
    useEffect(() => {
        if (focusJit <= jitHandled.current) return;
        jitHandled.current = focusJit;
        if (mode === 'edit' && jitGranted) setDraft('jit', true);
        if (jitBox.current) {
            jitBox.current.scrollIntoView?.({ block: 'center' });
            jitBox.current.focus();
        }
    }, [focusJit, mode, jitGranted, setDraft]);
    const args = argsFromText(argsText);
    const entryOK = python ? callableValid(entry) : entryValid(entry);
    const argsOK = python || argsValid(args);
    const workersOK = !python || (/^\d+$/.test(workers) && Number(workers) >= 1 && Number(workers) <= most);
    const healthOK = healthPathValid(health.trim());
    const valid = entryOK && argsOK && healthOK && workersOK;
    const prefix = 'runtime-' + mode;
    const bodyOf = (form: SettingsValues) => (python
        ? { kind: 'python', entry: form.entry.trim(), server: form.server, workers: Number(form.workers), health_path: form.health.trim() || '/' }
        // "jit" only when the box is shown: without it the server keeps the
        // record as it is (D-049).
        : { kind: 'program', entry: form.entry.trim(), args: argsFromText(form.argsText), health_path: form.health.trim() || '/', ...(jitShown ? { jit: form.jit } : {}) });

    const submit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (mode === 'edit') {
            save();
            return;
        }
        if (!valid) return;
        setBusy(true);
        const res = await sendJSON(base + '/create', 'POST', bodyOf(created));
        setBusy(false);
        if (await after(res)) {
            showToast('success', t('runtime.create.done'));
            onDone?.();
        }
    };

    const save = () => void draft.save(async (_changes, form) => {
        if (!valid) return 'refused';
        const res = await sendJSON(base + '/settings', 'PUT', bodyOf(form));
        // No answer, or a gateway's in the Panel's place: not known.
        if (!res || answerWasLost(res)) {
            await after(null);
            return 'unknown';
        }
        // settings_changed: the settings were changed meanwhile and nothing was
        // saved. after() reads the program again by itself; the form then shows
        // the current settings in place of the unsaved input (the refusal says
        // so), and the person makes the change again. Never "press Refresh".
        const changedMeanwhile = res.status === 409 && (await readApiError(res.clone())).reason === 'settings_changed';
        if (!(await after(res))) {
            if (changedMeanwhile) resetDraft();
            return 'refused';
        }
        showToast('success', t('runtime.settings.saved'));
        onDone?.();
        return 'saved';
    });

    const field = (name: keyof SettingsValues, children: ReactNode) => (mode === 'edit'
        ? <div className={`-mx-2 rounded-r px-2 py-1 ${draft.isChanged(name) ? changedRowClass : ''}`}>{draft.isChanged(name) && <p className="mb-1"><ChangedMark /></p>}{children}</div>
        : children);
    const locked = busy || draft.saving;

    return (
        <form className="space-y-3" onSubmit={(event) => void submit(event)} noValidate>
            {mode === 'edit' && <div className="text-sm font-medium text-fg">{t('runtime.settings.title')}</div>}
            {python && field('server', (
                <Field label={t('runtime.python.server')} htmlFor={prefix + '-server'}>
                    <select id={prefix + '-server'} className={`${inputClass} field-lg`} value={server} disabled={locked} onChange={(e) => set('server', e.target.value === 'asgi' ? 'asgi' : 'wsgi')}>
                        <option value="wsgi">{t('runtime.python.server.wsgi')}</option>
                        <option value="asgi">{t('runtime.python.server.asgi')}</option>
                    </select>
                </Field>
            ))}
            {field('entry', (
                <Field label={t(python ? 'runtime.python.callable' : 'runtime.entry')} htmlFor={prefix + '-entry'} hint={t(python ? 'runtime.python.callable.hint' : 'runtime.entry.hint')}>
                    <input id={prefix + '-entry'} className={`${inputClass} field-lg`} autoComplete="off" spellCheck={false} value={entry} disabled={locked} onChange={(e) => set('entry', e.target.value)} />
                </Field>
            ))}
            {entry !== '' && !entryOK && <p className="text-xs text-warning">{t(python ? 'err.RUNTIME_APP.python_settings' : 'err.RUNTIME_APP.entry_invalid', { max: most })}</p>}
            {python ? field('workers', (
                <Field label={t('runtime.python.workers')} htmlFor={prefix + '-workers'} hint={t('runtime.python.workers.hint', { max: most })}>
                    <input id={prefix + '-workers'} inputMode="numeric" className={`${inputClass} field-xs`} value={workers} disabled={locked} onChange={(e) => set('workers', e.target.value)} />
                </Field>
            )) : field('argsText', (
                <Field label={t('runtime.args')} htmlFor={prefix + '-args'} hint={t('runtime.args.hint', { placeholder: '{port}' })}>
                    <textarea id={prefix + '-args'} rows={3} className={inputClass + ' font-mono'} spellCheck={false} value={argsText} disabled={locked} onChange={(e) => set('argsText', e.target.value)} />
                </Field>
            ))}
            {!argsOK && <p className="text-xs text-warning">{t('err.RUNTIME_APP.args_invalid')}</p>}
            {jitShown && field('jit', (
                <div className="space-y-1 text-sm" data-runtime-jit-setting="">
                    <label className="flex items-start gap-2 text-fg">
                        <input ref={jitBox} type="checkbox" className="mt-0.5 h-4 w-4 accent-primary" checked={jit}
                            disabled={locked || (!jitGranted && !jit)} onChange={(e) => set('jit', e.target.checked)} />
                        {t('runtime.jit.label')}
                    </label>
                    <p className="text-xs text-fg-muted">{t('runtime.jit.hint')}</p>
                    {!jitGranted && <p className="text-xs text-warning" data-runtime-jit-not-granted="">{t('runtime.jit.notGranted', { grantor: grantorWords(kind.jit_grantor, t) })}</p>}
                    {mode === 'edit' && app?.deployed && app.jit && !jit && <p className="text-xs text-warning" data-runtime-jit-clearing="">{t('runtime.jit.clearing')}</p>}
                </div>
            ))}
            {!workersOK && <p className="text-xs text-warning">{t('runtime.python.workers.hint', { max: most })}</p>}
            {field('health', (
                <Field label={t('runtime.health')} htmlFor={prefix + '-health'} hint={t('runtime.health.hint')}>
                    <input id={prefix + '-health'} className={`${inputClass} field-lg`} autoComplete="off" spellCheck={false} value={health} disabled={locked} onChange={(e) => set('health', e.target.value)} />
                </Field>
            ))}
            {!healthOK && <p className="text-xs text-warning">{t('err.RUNTIME_APP.health_path_invalid')}</p>}
            {mode === 'edit' ? (
                <>
                    <p className="text-xs text-fg-subtle">{t('runtime.settings.applies')}</p>
                    <SaveBar
                        className="-mx-3 rounded-b-lg px-3 pb-0"
                        count={draft.count}
                        saving={draft.saving}
                        blockedBy={draft.held ? say('stale') : !valid ? t('runtime.settings.invalid') : undefined}
                        onSave={save}
                        onDiscard={draft.reset}
                    />
                </>
            ) : (
                <div className="flex flex-wrap gap-2">
                    <Button type="submit" variant="primary" icon={Plus} loading={busy} disabled={!valid}>
                        {t('runtime.create.button')}
                    </Button>
                </div>
            )}
        </form>
    );
}

interface EnvRow {
    id: number;
    key: string;
    /** Typed in this dialog only. A secret already on the server starts empty: its value is never sent to the screen. */
    value: string;
    secret: boolean;
    /** The key whose secret value the server holds, when this row started as one. */
    storedSecret: string;
}

/** The most values a program's environment holds (the server's limit). */
const ENV_MAX_ROWS = 64;

// The environment, as one list: saving sends the full list and the server
// removes what is not in it. A secret already set shows only that it is set;
// leaving its field empty keeps the value on the server. The same window
// serves uploaded programs and Python apps (AppCard).
function EnvDialog({ app, base, after, onClose }: { app: RuntimeApp; base: string; after: After; onClose: () => void }) {
    const { t } = useI18n();
    const nextID = useRef(app.env.length);
    const [rows, setRows] = useState<EnvRow[]>(() => app.env.map((entry, i) => ({
        id: i, key: entry.key, value: entry.secret ? '' : (entry.value ?? ''), secret: entry.secret, storedSecret: entry.secret ? entry.key : '',
    })));
    const [busy, setBusy] = useState(false);
    const keeps = (row: EnvRow) => row.secret && row.storedSecret !== '' && row.storedSecret === row.key && row.value === '';
    const problems = rows.map((row) => {
        const key = row.key.trim();
        const why = envKeyProblem(key);
        if (why) return t(('runtime.env.problem.' + why) as TranslationKey, { key: key || '—' });
        if (rows.filter((other) => other.key.trim() === key).length > 1) return t('runtime.env.problem.twice', { key });
        if (!keeps(row) && (row.value === '' || row.value.length > 4096 || /[\u0000-\u001f\u007f]/.test(row.value))) return t('runtime.env.problem.value', { key });
        return '';
    });
    const ready = rows.length <= ENV_MAX_ROWS && problems.every((p) => p === '');
    // 5 Dec 2026: "Paste several" adds or replaces rows from NAME=value lines;
    // nothing is sent before Save. A row not named in the text (a secret
    // included) stays as it is.
    // "Birkaç tane yapıştır": AD=değer satırlarından satır ekler ya da değiştirir.
    const pasteID = useId();
    const [pasting, setPasting] = useState(false);
    const [pasteText, setPasteText] = useState('');
    const [pasteResult, setPasteResult] = useState<{ added: number; replaced: number; same: number; problems: EnvPasteProblem[] } | null>(null);
    const refusedNames = { names: RUNTIME_REFUSED_ENV_KEYS.join(', '), prefixes: RUNTIME_REFUSED_ENV_PREFIXES.join(', ') };
    const applyPaste = () => {
        const { entries, problems: refused } = parseEnvPaste(pasteText);
        const next = [...rows];
        let added = 0;
        let replaced = 0;
        // alpha.159 (lab): a line whose name is in the list with the same
        // visible value is neither added nor replaced. A kept secret's value
        // is not on the page, so a value pasted for it counts as replaced.
        // Listede aynı görünen değerle olan ad ne eklenir ne değiştirilir.
        let same = 0;
        const problemsNow = [...refused];
        for (const entry of entries) {
            const at = next.findIndex((row) => row.key.trim() === entry.key);
            if (at >= 0 && !keeps(next[at]) && next[at].value === entry.value) {
                same++;
            } else if (at >= 0) {
                next[at] = { ...next[at], key: entry.key, value: entry.value, secret: next[at].secret || envLooksSecret(entry.key, entry.value) };
                replaced++;
            } else if (next.length >= ENV_MAX_ROWS) {
                problemsNow.push({ line: entry.line, why: 'limit', key: entry.key });
            } else {
                next.push({ id: nextID.current++, key: entry.key, value: entry.value, secret: envLooksSecret(entry.key, entry.value), storedSecret: '' });
                added++;
            }
        }
        problemsNow.sort((a, b) => a.line - b.line);
        setRows(next);
        setPasteResult({ added, replaced, same, problems: problemsNow });
        // The text stays only while a line of it needs the person's eye.
        if (problemsNow.length === 0) setPasteText('');
    };
    // alpha.132: what differs from the list the dialog opened with. Save is
    // offered only for a change; closing or leaving with one asks first.
    // Pencerenin açıldığı listeden farklı olan; Kaydet yalnız bir değişiklik için sunulur.
    const opened = useMemo(() => app.env.map((entry, i) => ({ id: i, key: entry.key, value: entry.secret ? '' : (entry.value ?? ''), secret: entry.secret })), [app.env]);
    const rowChanged = (row: EnvRow) => {
        const was = opened.find((item) => item.id === row.id);
        return !was || was.key !== row.key || was.value !== row.value || was.secret !== row.secret;
    };
    const changed = rows.length !== opened.length || rows.some(rowChanged);
    useLeaveGuard(changed ? 'some' : 0);
    const close = () => void (changed ? confirmLeaveIfDirty() : Promise.resolve(true)).then((go) => go && onClose());
    const update = (id: number, change: Partial<EnvRow>) => setRows((list) => list.map((row) => (row.id === id ? { ...row, ...change } : row)));

    const submit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (!ready || !changed) return;
        setBusy(true);
        const entries = rows.map((row) => {
            const key = row.key.trim();
            if (row.secret) return row.value === '' ? { key, secret: true } : { key, value: row.value, secret: true };
            return { key, value: row.value, secret: false };
        });
        let res: Response | null = null;
        try {
            res = await fetch(base + '/env', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ entries }) });
        } catch {
            res = null;
        }
        setBusy(false);
        if (await after(res)) {
            showToast('success', t('runtime.env.saved'));
            onClose();
        }
    };

    return (
        <Dialog id="runtime-env" title={t('runtime.env.title')} icon={KeyRound} width="2xl" busy={busy} onDismiss={close} onSubmit={(event) => void submit(event)} noValidate
            actions={<><Button type="button" onClick={close} disabled={busy}>{t('common.cancel')}</Button><Button type="submit" variant="primary" loading={busy} disabled={!ready || !changed}>{t('runtime.env.save')}</Button></>}>
            <div className="space-y-3 text-sm">
                <p className="text-fg-muted">{t('runtime.env.hint')}</p>
                {rows.length === 0 && <p className="text-fg-subtle">{t('runtime.env.empty')}</p>}
                {rows.length > 0 && (
                    <div className="space-y-1.5" data-runtime-env-list="">
                        {rows.map((row, i) => (
                            // One compact line per value on a wide screen (name, value,
                            // Secret, remove); stacked only on a narrow one.
                            // alpha.159 (lab shots): the name has a fixed, narrower
                            // size and the value takes the rest; on a phone both
                            // take the full row. The leading edge is always 2px and
                            // the "Changed" mark always has its place, so nothing in
                            // the row moves when it becomes changed.
                            // Geniş ekranda her değer tek satır; dar ekranda alt alta,
                            // ad ve değer aynı genişlikte. Satır değişince hiçbir şey kaymaz.
                            <div key={row.id} className={`rounded-lg border border-l-2 border-border px-2 py-1.5 ${rowChanged(row) ? changedRowClass : ''}`} data-runtime-env-row={row.key}>
                                <div className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:gap-2" data-runtime-env-line="">
                                    <input aria-label={t('runtime.env.key')} placeholder={t('runtime.env.key')} className={`${inputClass} font-mono field-key shrink-0`} autoComplete="off" spellCheck={false}
                                        aria-invalid={problems[i] ? true : undefined}
                                        value={row.key} onChange={(e) => update(row.id, { key: e.target.value.toUpperCase() })} />
                                    <div className="min-w-0 flex-1">
                                        {row.secret ? (
                                            <PasswordInput aria-label={t('runtime.env.value')} autoComplete="new-password" size="full" className="font-mono"
                                                title={keeps(row) ? t('runtime.env.secretSet') : undefined}
                                                placeholder={keeps(row) || (row.storedSecret !== '' && row.storedSecret === row.key) ? t('runtime.env.secretReplace') : t('runtime.env.value')}
                                                value={row.value} onChange={(value) => update(row.id, { value })} />
                                        ) : (
                                            <input aria-label={t('runtime.env.value')} placeholder={t('runtime.env.value')} className={`${inputClass} font-mono field-full`} autoComplete="off" spellCheck={false}
                                                value={row.value} onChange={(e) => update(row.id, { value: e.target.value })} />
                                        )}
                                    </div>
                                    <div className="flex shrink-0 items-center gap-2">
                                        <label className="flex items-center gap-1.5 whitespace-nowrap text-xs text-fg-muted">
                                            <input type="checkbox" className="h-3.5 w-3.5 accent-primary" checked={row.secret}
                                                onChange={(e) => update(row.id, { secret: e.target.checked, value: e.target.checked ? row.value : (keeps(row) ? '' : row.value) })} />
                                            {t('runtime.env.secret')}
                                        </label>
                                        <ChangedMark placeOnly={!rowChanged(row)} />
                                        <Button type="button" icon={X} aria-label={t('runtime.env.removeRow', { key: row.key || '—' })} onClick={() => setRows((list) => list.filter((other) => other.id !== row.id))} />
                                    </div>
                                </div>
                                {problems[i] && (
                                    <p className="mt-1 text-xs text-warning" data-runtime-env-problem="">
                                        {problems[i]}
                                        {envKeyProblem(row.key.trim()) === 'reserved' && <> {t('runtime.env.refusedNames', refusedNames)}</>}
                                    </p>
                                )}
                            </div>
                        ))}
                    </div>
                )}
                <div className="flex flex-wrap gap-2">
                    <Button type="button" icon={Plus} disabled={rows.length >= ENV_MAX_ROWS}
                        onClick={() => setRows((list) => [...list, { id: nextID.current++, key: '', value: '', secret: false, storedSecret: '' }])}>
                        {t('runtime.env.add')}
                    </Button>
                    <Button type="button" icon={ClipboardPaste} aria-expanded={pasting} onClick={() => setPasting((open) => !open)} data-runtime-env-paste-toggle="">
                        {t('runtime.env.paste')}
                    </Button>
                </div>
                {pasting && (
                    <div className="space-y-2 rounded-lg border border-border bg-surface-2 p-3" data-runtime-env-paste="">
                        <Field label={t('runtime.env.pasteLabel')} hint={t('runtime.env.pasteHint')} htmlFor={pasteID}>
                            <textarea id={pasteID} className={`${inputClass} field-full min-h-[7rem] font-mono text-xs`} autoComplete="off" spellCheck={false}
                                placeholder={'DATABASE_URL=postgres://…\nAPI_TOKEN=…'} value={pasteText} onChange={(e) => setPasteText(e.target.value)} />
                        </Field>
                        <Button type="button" variant="primary" disabled={pasteText.trim() === ''} onClick={applyPaste} data-runtime-env-paste-add="">
                            {t('runtime.env.pasteAdd')}
                        </Button>
                        {pasteResult && (
                            <div className="space-y-1 text-xs" role="status" data-runtime-env-paste-result="">
                                <p className="text-fg-muted">{pasteResult.same === 0 ? t('runtime.env.pasteDone', { added: pasteResult.added, replaced: pasteResult.replaced })
                                    : pasteResult.added + pasteResult.replaced === 0 ? t('runtime.env.pasteAllSame', { same: pasteResult.same })
                                    : t('runtime.env.pasteDoneSame', { added: pasteResult.added, replaced: pasteResult.replaced, same: pasteResult.same })}</p>
                                {pasteResult.problems.length > 0 && (
                                    <ul className="space-y-0.5 text-warning" data-runtime-env-paste-problems="">
                                        {pasteResult.problems.map((p) => (
                                            <li key={p.line + p.why} data-runtime-env-paste-line={p.line}>{t(('runtime.env.pasteLine.' + p.why) as TranslationKey, { line: p.line, key: p.key, max: ENV_MAX_ROWS })}</li>
                                        ))}
                                    </ul>
                                )}
                                {pasteResult.problems.some((p) => p.why === 'reserved') && <p className="text-fg-muted">{t('runtime.env.refusedNames', refusedNames)}</p>}
                            </div>
                        )}
                    </div>
                )}
                {app.deployed && <p className="text-xs text-fg-subtle">{t('runtime.env.restart')}</p>}
            </div>
        </Dialog>
    );
}
