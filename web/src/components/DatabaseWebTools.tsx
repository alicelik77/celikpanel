import { useEffect, useRef, useState } from 'react';
import { ExternalLink } from 'lucide-react';
import { Link } from '../router';
import { useI18n } from '../i18n';
import { useAuth } from '../auth/AuthContext';
import { Button } from './ui';
import { AdminInstallLink } from './AdminInstallLink';
import { CopyCommand } from './CopyCommand';
import { readApiError } from '../lib/apiError';
import { useRemote } from '../lib/remote';
import type { CapabilitiesRemote } from '../lib/hostingCapabilities';
import { checkDbToolsPort, openDatabaseTool, DB_TOOLS_PORT, type DbToolsPortCheck } from '../lib/dbToolsOpen';
import { dbToolsDoorTranslation, type DbToolsDoorKey } from '../i18n/dbToolsDoor';

// The database web tools (phpMyAdmin / phpPgAdmin) of a domain's databases (slice B1, 30 November 2026). They open
// on their own door, port 1924 of the panel's host name (lib/dbToolsOpen.ts; cmd/panel/dbtool_gate.go): Open makes
// a one-time pass and sends a new window there; while it is made the button says so; a refusal is said beside it
// with what to do; a browser that blocks the window gets a link. The card says where the tools open, what the
// firewall lets in (for the administrator) and checks the port from this browser. Installed → Open; parent
// engine present but the tool not → the administrator installs it from here, anyone else reads who does. The card
// is drawn only for a known answer of the capabilities.
//
// Veritabanı web araçları kendi kapılarında (1924) açılır: Aç tek kullanımlık geçiş üretir ve yeni pencereyi oraya
// gönderir; ret düğmenin yanında ne yapılacağıyla söylenir.

const STATUS_URL = '/api/v1/dbtools/status';
const PORT_ACTION_URL = '/api/v1/metrics/dbtools-port';
const LINK_LIFE_MS = 55_000;
const PORT_FINDER = "sudo ss -ltnp 'sport = :1924'";

interface DoorStatus {
    state: 'listening' | 'conflict' | 'starting' | 'off' | string;
    cause?: string;
    site?: string;
    firewall?: string;
    // Slice C1, every role: CelikPanel's firewall lets 1924 in by itself within minutes of the panel's start
    // (opening), or that step ended without letting it in (not_let_in).
    opening?: boolean;
    not_let_in?: boolean;
}

function decodeStatus(raw: unknown): DoorStatus {
    const body = raw as Partial<DoorStatus> | null;
    if (!body || typeof body !== 'object' || typeof body.state !== 'string') throw new Error('shape');
    return {
        state: body.state,
        cause: typeof body.cause === 'string' ? body.cause : undefined,
        site: typeof body.site === 'string' ? body.site : undefined,
        firewall: typeof body.firewall === 'string' ? body.firewall : undefined,
        opening: body.opening === true,
        not_let_in: body.not_let_in === true,
    };
}

type Said = { tool: string; text: string } | null;

export function DBToolsCard({ capabilities }: { capabilities: CapabilitiesRemote }) {
    const { t, locale } = useI18n();
    const say = (key: DbToolsDoorKey, values?: Record<string, string | number>) => dbToolsDoorTranslation(locale, key, values);
    const isAdmin = useAuth().role === 'admin';
    const status = useRemote(STATUS_URL, decodeStatus);
    const [busy, setBusy] = useState<string | null>(null);
    const [said, setSaid] = useState<Said>(null);
    const [link, setLink] = useState<{ tool: string; url: string; until: number } | null>(null);
    const [portBusy, setPortBusy] = useState<'listen' | 'firewall' | null>(null);
    const [portSaid, setPortSaid] = useState<string | null>(null);
    const [check, setCheck] = useState<DbToolsPortCheck | 'checking' | null>(null);
    const checkedOnce = useRef(false);

    const runCheck = async () => {
        setCheck('checking');
        setCheck(await checkDbToolsPort({
            send: (url, init) => fetch(url, init),
            protocol: window.location.protocol,
            hostname: window.location.hostname,
            events: document as unknown as Parameters<typeof checkDbToolsPort>[0]['events'],
        }));
    };
    // Slice B1 fix round (point 8a): the port is checked by itself ONCE when the card shows an installed tool, so a
    // port closed in front of the server is said beside Open before a window is opened onto a browser's timeout
    // page. No polling; Open stays usable meanwhile; the button checks again on demand.
    const showsTool = capabilities.state === 'known'
        && capabilities.value.db_tools.some((id) => (id === 'phpmyadmin' && capabilities.value.database_servers.includes('mariadb'))
            || (id === 'phppgadmin' && capabilities.value.database_servers.includes('postgresql')));
    // Second fix round (point 5e): the check runs only while the door is listening. Beside a "held by the panel, a
    // site or another program" line (or no HTTPS) a failed check would wrongly speak of a firewall or a certificate.
    const door = status.remote.state === 'known' ? status.remote.value : status.remote.state === 'unknown' ? status.remote.previous?.value : undefined;
    const listening = door?.state === 'listening';
    useEffect(() => {
        if (!showsTool || !listening || checkedOnce.current) return;
        checkedOnce.current = true;
        void runCheck();
        // eslint-disable-next-line react-hooks/exhaustive-deps -- once, when an installed tool is first shown on a listening door
    }, [showsTool, listening]);

    if (capabilities.state !== 'known') return null;
    const caps = capabilities.value;
    const tools = [
        { id: 'phpmyadmin', label: 'phpMyAdmin', engine: 'mariadb' },
        { id: 'phppgadmin', label: 'phpPgAdmin', engine: 'postgresql' },
    ];
    const installed = new Set(caps.db_tools);
    const engines = new Set(caps.database_servers);
    // Only tools whose parent engine is installed are relevant here.
    const relevant = tools.filter((tl) => engines.has(tl.engine));
    if (relevant.length === 0) return null;
    const anyInstalled = relevant.some((tl) => installed.has(tl.id));
    // Slice C1: one tools cookie per browser, so opening one tool closes the other's window; said before Open is pressed.
    const bothInstalled = relevant.length === 2 && relevant.every((tl) => installed.has(tl.id));
    const held = door?.state === 'conflict';
    const address = `https://${window.location.hostname}:${DB_TOOLS_PORT}`;

    const open = async (tool: { id: string; label: string }) => {
        setSaid(null);
        setLink(null);
        setBusy(tool.id);
        try {
            const outcome = await openDatabaseTool(tool.id, {
                open: (url, target) => window.open(url, target),
                send: (url, init) => fetch(url, init),
                hostname: window.location.hostname,
            });
            const name = tool.label;
            switch (outcome.kind) {
                case 'opened':
                    return;
                case 'link':
                    setLink({ tool: tool.id, url: outcome.url, until: Date.now() + LINK_LIFE_MS });
                    // Drawn again when the pass is too old, so the link is not offered then.
                    window.setTimeout(() => setLink((shown) => (shown ? { ...shown } : shown)), LINK_LIFE_MS);
                    return;
                case 'unanswered':
                    setSaid({ tool: tool.id, text: say('dbtd.noAnswer', { name }) });
                    return;
            }
            const byCode: Record<string, DbToolsDoorKey> = {
                DBTOOL_NOT_INSTALLED: 'dbtd.notInstalled',
                DBTOOL_REMOVING: 'dbtd.removing',
                DBTOOLS_STATE_UNKNOWN: 'dbtd.stateUnknown',
                DBTOOLS_TOO_MANY_PASSES: 'dbtd.tooMany',
            };
            if (outcome.code === 'DBTOOLS_PORT_UNAVAILABLE') {
                // The card's own line says why and what to do; without HTTPS there is no door at all.
                void status.retry();
                setSaid({
                    tool: tool.id,
                    text: outcome.reason === 'off' ? say('dbtd.off')
                        : outcome.reason === 'starting' || !outcome.reason ? say('dbtd.starting')
                            : outcome.reason === 'unchecked' ? say('dbtd.port.uncheckedNotAdmin') : say('dbtd.port.stillClosed'),
                });
                return;
            }
            const key = byCode[outcome.code];
            setSaid({ tool: tool.id, text: key ? say(key, { name }) : say('dbtd.refused', { name, reason: outcome.message || String(outcome.status) }) });
        } finally {
            setBusy(null);
        }
    };

    const portAction = async (action: 'listen' | 'firewall') => {
        setPortSaid(null);
        setPortBusy(action);
        try {
            const response = await fetch(PORT_ACTION_URL, {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action }),
            });
            if (!response.ok) {
                const error = await readApiError(response);
                setPortSaid(action === 'firewall' ? say('dbtd.fw.openFailed', { reason: error.message || String(response.status) }) : say('dbtd.port.stillClosed'));
            }
        } catch {
            setPortSaid(say('dbtd.noAnswer', { name: 'phpMyAdmin / phpPgAdmin' }));
        } finally {
            setPortBusy(null);
            void status.retry();
        }
    };

    const offLine = door?.state === 'off' && (
        <p className="mb-3 rounded-lg border border-border-strong bg-surface p-3 text-sm text-fg" role="status" data-dbtools-off="">{say('dbtd.off')}</p>
    );

    const heldLine = held && (
        <div className="mb-3 rounded-lg border border-border-strong bg-surface p-3 text-sm text-fg" role="status" data-dbtools-held={door?.cause ?? ''}>
            {!isAdmin ? (
                <p>{say(door?.cause === 'unchecked' ? 'dbtd.port.uncheckedNotAdmin' : 'dbtd.port.notAdmin')}</p>
            ) : door?.cause === 'unchecked' ? (
                <>
                    <p>{say('dbtd.port.unchecked')}</p>
                    <Button className="mt-2" loading={portBusy === 'listen'} disabled={portBusy !== null} onClick={() => void portAction('listen')}>{say('dbtd.port.retry')}</Button>
                </>
            ) : door?.cause === 'panel' ? (
                <>
                    <p>{say('dbtd.port.panel')}</p>
                    <Link to="/settings?section=panel" className="mt-2 inline-block font-semibold text-primary max-sm:min-h-11">{say('dbtd.port.panelAction')}</Link>
                </>
            ) : door?.cause === 'site' && door.site ? (
                <>
                    <p>{say('dbtd.port.site', { site: door.site })}</p>
                    <div className="mt-2 flex flex-wrap items-center gap-3">
                        <Link to={`/domains/${encodeURIComponent(door.site)}`} className="font-semibold text-primary max-sm:min-h-11">{say('dbtd.port.siteAction', { site: door.site })}</Link>
                        <Button loading={portBusy === 'listen'} disabled={portBusy !== null} onClick={() => void portAction('listen')}>{say('dbtd.port.retry')}</Button>
                    </div>
                </>
            ) : (
                <>
                    <p>{say('dbtd.port.other')}</p>
                    <CopyCommand command={PORT_FINDER} />
                    <Button className="mt-2" loading={portBusy === 'listen'} disabled={portBusy !== null} onClick={() => void portAction('listen')}>{say('dbtd.port.retry')}</Button>
                </>
            )}
            {portBusy === 'listen' && <p className="mt-2 text-fg-muted">{say('dbtd.port.retrying')}</p>}
        </div>
    );

    const firewallLine = isAdmin && anyInstalled && !held && door?.firewall && door.firewall !== 'applied' && (
        <div className="mt-3 text-xs text-fg-muted" data-dbtools-firewall={door.firewall}>
            <p>
                {door.firewall === 'off' ? say('dbtd.fw.off')
                    : door.firewall === 'not_applied' ? say('dbtd.fw.notApplied')
                        : door.firewall === 'failed' ? say('dbtd.fw.failed') : say('dbtd.fw.unknown')}
            </p>
            {(door.firewall === 'not_applied' || door.firewall === 'failed') && (
                <Button className="mt-2" loading={portBusy === 'firewall'} disabled={portBusy !== null} onClick={() => void portAction('firewall')}>
                    {portBusy === 'firewall' ? say('dbtd.fw.opening') : say('dbtd.fw.open')}
                </Button>
            )}
        </div>
    );

    // Beside the Open buttons: a port that does not answer names both causes the check cannot tell apart, and the
    // tools' address to open once for the certificate. Slice C1: when the panel knows the cause - its own firewall
    // lets 1924 in by itself in the first minutes after a start, or that step ended without letting it in - a
    // customer or a reseller reads that cause instead (the administrator's own firewall line above says it).
    const knownCause = !isAdmin && check && check !== 'checking' && check.kind === 'no_answer'
        ? (door?.opening ? say('dbtd.check.opening') : door?.not_let_in ? say('dbtd.check.notLetIn') : null)
        : null;
    const checkLine = check && (
        <div className="mt-2 text-xs text-fg" role="status" data-dbtools-check={check === 'checking' ? 'checking' : check.kind}>
            <p>
                {check === 'checking' ? say('dbtd.checking')
                    : check.kind === 'answers' ? say('dbtd.check.answers')
                        : check.kind === 'no_answer' ? (knownCause ?? say('dbtd.check.noAnswer'))
                            : check.why === 'not_https' ? say('dbtd.check.notHttps') : say('dbtd.check.blocked')}
            </p>
            {check !== 'checking' && check.kind === 'no_answer' && !knownCause && (
                <a href={`${address}/`} target="_blank" rel="noopener noreferrer" className="font-semibold text-primary underline underline-offset-2 max-sm:min-h-11"
                    data-dbtools-cert-link="">
                    {say('dbtd.check.certLink', { address })}
                </a>
            )}
        </div>
    );

    return (
        <div className="rounded-lg border border-border bg-surface-2/50 p-4" data-dbtools-card="">
            <h4 className="mb-1 text-sm font-semibold text-fg">{t('dbtools.title')}</h4>
            <p className="mb-3 text-xs text-fg-subtle">{t('dbtools.hint')}</p>
            {offLine}
            {heldLine}
            {portSaid && <p className="mb-3 text-sm text-danger" role="alert">{portSaid}</p>}
            <div className="flex flex-wrap gap-2">
                {relevant.map((tl) =>
                    installed.has(tl.id) ? (
                        <div key={tl.id} className="flex flex-col gap-1">
                            <Button
                                variant="primary"
                                icon={ExternalLink}
                                loading={busy === tl.id}
                                disabled={busy !== null || held}
                                onClick={() => void open(tl)}
                                data-dbtool-open={tl.id}
                            >
                                {busy === tl.id ? say('dbtd.opening', { name: tl.label }) : t('dbtools.open', { name: tl.label })}
                            </Button>
                            {said?.tool === tl.id && <p className="max-w-sm text-xs text-danger" role="alert" data-dbtool-refusal={tl.id}>{said.text}</p>}
                            {link?.tool === tl.id && (
                                <p className="max-w-sm text-xs text-fg" data-dbtool-link={tl.id}>
                                    {Date.now() < link.until ? (
                                        <>
                                            {say('dbtd.blocked', { name: tl.label })}{' '}
                                            <a href={link.url} target="_blank" rel="noopener noreferrer" className="font-semibold text-primary underline underline-offset-2"
                                                onClick={() => window.setTimeout(() => setLink(null), 0)}>
                                                {say('dbtd.blockedLink', { name: tl.label })}
                                            </a>
                                        </>
                                    ) : say('dbtd.linkOld', { name: tl.label })}
                                </p>
                            )}
                        </div>
                    ) : (
                        // alpha.127: the administrator installs the tool from here
                        // (its own install window); anyone else is told who does.
                        <AdminInstallLink
                            key={tl.id}
                            component={tl.id}
                            fallback={
                                <span className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface px-3 py-1.5 text-xs font-medium text-fg-subtle">
                                    {t('dbtools.install', { name: tl.label })}
                                </span>
                            }
                        />
                    ),
                )}
            </div>
            {bothInstalled && <p className="mt-2 text-xs text-fg-muted" data-dbtools-one-at-a-time="">{say('dbtd.oneAtATime')}</p>}
            {anyInstalled && listening && checkLine}
            {anyInstalled && (
                <div className="mt-3 space-y-1 text-xs text-fg-muted">
                    <p>{say('dbtd.where', { address })}</p>
                    <p>{say('dbtd.import')}</p>
                    {listening && (
                        <Button className="mt-1" loading={check === 'checking'} onClick={() => void runCheck()} data-dbtools-check-run="">{say('dbtd.check')}</Button>
                    )}
                </div>
            )}
            {firewallLine}
        </div>
    );
}
