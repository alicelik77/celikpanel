import { lazy, Suspense, useEffect, useState } from 'react';
import { Boxes, FileText, RefreshCw, ScrollText, Search } from 'lucide-react';
import { ServiceShell } from './ServiceShell';
import { PHPToolVersion } from './PHPToolVersion';
import { RepoCard } from './RepoCard';
import { OfferedVersionsCard } from './OfferedVersionsCard';
import { RoundcubeUpdateCard } from './RoundcubeUpdateCard';
import { IsolationFact } from './AppAccountLine';
import { phpToolForService } from '../lib/phpTools';
import { SecurityEmergencySection } from './SecurityEmergency';
import { EMERGENCY_COMPONENTS } from '../lib/securityEmergency';
import { Checking, CouldNotCheck, KnownEmpty, RemoteGate } from './ui';
import { useI18n } from '../i18n';
import { apiErrorText } from '../lib/apiError';
import { componentName } from '../lib/componentName';
import { decodeListIn, lastKnown, mapRemote, useRemote } from '../lib/remote';
import { useManagedServices, useStoredRecordCheck, type ManagedServicesSnapshot } from '../lib/managedServices';

// Webmail's address card is loaded only on Roundcube's page (alpha.139): the
// other component pages do not carry it and its record flows.
// Web postası adres kartı yalnız Roundcube sayfasında yüklenir.
const WebmailAddressCard = lazy(() => import('./WebmailAddressCard').then((module) => ({ default: module.WebmailAddressCard })));

interface Instance {
    version: string;
    unit: string;
    path: string;
    managed: boolean;
    status: string;
}

interface Component {
    id: string;
    name: string;
    description: string;
    icon: string;
    category: string;
    kind: string;
    unit?: string;
    status: string;
    /** null = never observed on this host, which is not the same as absent. */
    /** null = bu makinede hiç gözlenmedi; bu, yok demek değildir. */
    is_installed: boolean | null;
    versions: string[];
    instances?: Instance[];
    packages?: string[];
    ports?: string[];
    config_files?: { path: string; is_managed: boolean }[];
}

// One component's record in the stored scan, or null when the scan has no
// such component.
// Kayıtlı taramada bir bileşenin kaydı; taramada öyle bir bileşen yoksa null.
function componentIn(snapshot: ManagedServicesSnapshot, serviceId: string): Component | null {
    return (snapshot.services.find((service) => service.id === serviceId) as Component | undefined) ?? null;
}

// The generic component page. Nine components had a hand-written management
// page; every other one — Rspamd, ClamAV, Redis, Memcached, Node — showed a
// Manage button that led to a dead end (operator, 25 Jul: "birçok servisin
// manage'i doğru düzgün çalışmıyor. dinamik manage sistemi yok sanırım").
//
// The fix is not nine more hand-written pages — that list would rot the same
// way the scanner's hand-written unit list did. This page is DERIVED: it shows
// what the panel already knows about any component (unit, kind, versions,
// packages, ports, config files) plus the one thing every daemon has and
// nobody could see from the panel — its own journal. A component added to the
// catalogue tomorrow gets a working Manage page without touching this file.
//
// Genel bileşen sayfası. Dokuz bileşenin elle yazılmış yönetim sayfası vardı;
// geri kalan her biri — Rspamd, ClamAV, Redis, Memcached, Node — çıkmaz sokağa
// çıkan bir Yönet düğmesi gösteriyordu (operatör, 25 Tem: "birçok servisin
// manage'i doğru düzgün çalışmıyor. dinamik manage sistemi yok sanırım").
//
// Çözüm dokuz elle yazılmış sayfa daha değil — öyle bir liste, tarayıcının elle
// yazılmış unit listesi gibi çürürdü. Bu sayfa TÜRETİLİR: panelin herhangi bir
// bileşen hakkında zaten bildiklerini (unit, tür, sürümler, paketler, portlar,
// ayar dosyaları) ve her daemon'da bulunup panelden görülemeyen tek şeyi —
// kendi günlüğünü — gösterir. Yarın kataloğa eklenen bir bileşen, bu dosyaya
// dokunulmadan çalışan bir Yönet sayfasına kavuşur.
export function ComponentDetail({ serviceId, onBack, onSelectConfig }: { serviceId: string; onBack: () => void; onSelectConfig?: (path: string) => void }) {
    const { t } = useI18n();
    const catalogue = useManagedServices();
    // On an unchecked host this record carries no unit, no versions and no
    // config files — not because there are none, but because nobody has
    // looked. The moment the shell resolves that (the operator's check, or a
    // finished install) this copy is stale, and a stale copy under a resolved
    // header would state absences as facts. So it is reread.
    // Bakılmamış bir makinede bu kayıtta unit, sürüm ve ayar dosyası yoktur —
    // yok oldukları için değil, bakılmadığı için. Kabuk durumu çözdüğü anda
    // bu kopya bayatlar ve çözülmüş bir başlığın altındaki bayat kopya
    // yoklukları olgu diye söyler; bu yüzden yeniden okunur.
    const [recordToken, setRecordToken] = useState(0);
    const reread = catalogue.retry;

    useEffect(() => {
        if (recordToken > 0) void reread();
    }, [serviceId, recordToken]);

    // The name is the record's once the server has given one; until then the
    // id stands in the title. Start and stop are the shell's, from its own
    // record: this page names no unit for them.
    // Ad, sunucu verdiğinde kaydın adıdır; o zamana dek başlıkta kimlik durur.
    // Başlat ve durdur kabuğundur, kendi kaydından: bu sayfa onlar için birim
    // adlandırmaz.
    const known = lastKnown(catalogue.remote);
    const record = known ? componentIn(known.value, serviceId) : undefined;
    const name = record ? componentName(record, t) : serviceId;

    return (
        <ServiceShell
            serviceId={serviceId}
            name={name}
            icon={Boxes}
            onBack={onBack}
            onServiceRefreshed={() => setRecordToken((token) => token + 1)}
        >
            {/* alpha.104: the PHP version a PHP tool runs on is chosen here.
                Bir PHP aracının PHP sürümü burada seçilir. */}
            {phpToolForService(serviceId) && record?.is_installed === true && (
                <div className="mb-6">
                    <PHPToolVersion serviceId={serviceId} tool={phpToolForService(serviceId)!} />
                </div>
            )}
            {/* alpha.108 (D-038 §14): which Node.js versions customers are offered. */}
            {serviceId === 'node' && record?.is_installed === true && (
                <div className="mb-6 empty:hidden">
                    <OfferedVersionsCard component="node" installed={(record.instances ?? []).filter((i) => i.managed).map((i) => i.version)} />
                </div>
            )}
            {/* alpha.107: an enabled vendor repository's card (D-038 §12). */}
            <div className="mb-6 empty:hidden"><RepoCard serviceId={serviceId} /></div>
            {/* alpha.107 (D-038 §6): where isolation is shared, said as a fact. */}
            {(serviceId === 'roundcube' || serviceId === 'phpmyadmin' || serviceId === 'phppgadmin') && (
                <div className="mb-6"><IsolationFact kind="tools" /></div>
            )}
            {/* R4a: websites cannot reach a cache server (the reach table). */}
            {(serviceId === 'redis' || serviceId === 'valkey' || serviceId === 'memcached') && (
                <div className="mb-6"><IsolationFact kind="cache" /></div>
            )}
            {/* alpha.110: webmail's own address, above its updates (webmail never runs on the panel's origin). */}
            {serviceId === 'roundcube' && record?.is_installed === true && (
                <div className="mb-6"><Suspense fallback={null}><WebmailAddressCard /></Suspense></div>
            )}
            {/* alpha.107: webmail's own updates (D-038 §9). */}
            {serviceId === 'roundcube' && record?.is_installed === true && (
                <div className="mb-6"><RoundcubeUpdateCard /></div>
            )}
            <ComponentPanels serviceId={serviceId} onSelectConfig={onSelectConfig} />
        </ServiceShell>
    );
}

// ComponentPanels: the derived sections, exported so the SPECIALISED pages can
// append them under their own content. Before this, a page like vsftpd's was
// an empty "coming soon" shell while the panel already KNEW its config file,
// its ports and its journal — the knowledge existed, only the page refused to
// show it (operator, 25 Jul: "birçok servisin manage sayfaları berbat").
// `show` lets a page skip sections it already covers better (PostgreSQL and
// MariaDB have real config editors, so they hide the plain file list).
//
// ComponentPanels: türetilmiş bölümler; ÖZEL sayfalar kendi içeriklerinin
// altına ekleyebilsin diye dışa açıldı. Bundan önce vsftpd'ninki gibi bir
// sayfa boş bir "yakında" kabuğuyken panel onun ayar dosyasını, portlarını ve
// günlüğünü zaten BİLİYORDU — bilgi vardı, yalnız sayfa göstermeyi
// reddediyordu (operatör, 25 Tem: "birçok servisin manage sayfaları berbat").
// `show`, bir sayfanın zaten daha iyi kapsadığı bölümü atlamasını sağlar
// (PostgreSQL ve MariaDB'nin gerçek ayar editörleri var; düz dosya listesini
// gizlerler).
export function ComponentPanels({
    serviceId,
    onSelectConfig,
    show,
}: {
    serviceId: string;
    onSelectConfig?: (path: string) => void;
    show?: { facts?: boolean; configs?: boolean; journal?: boolean };
}) {
    const { t } = useI18n();
    // The same read the page above makes, so the two share one request.
    // Üstteki sayfanın yaptığı okumanın aynısı; ikisi tek isteği paylaşır.
    const catalogue = useManagedServices();
    const check = useStoredRecordCheck(catalogue);
    const record = mapRemote(catalogue.remote, (snapshot) => componentIn(snapshot, serviceId));
    const want = { facts: true, configs: true, journal: true, ...show };

    // Nothing below is drawn from a record that has not arrived: no "no
    // configuration files", no log of a unit nobody named.
    // Aşağıdaki hiçbir şey, gelmemiş bir kayıttan çizilmez.
    return (
        <div className="mt-6 space-y-6 first:mt-0">
            {/* A stored record the server cannot verify is answered by the
                conditional check, not reported as unreadable (D-032). */}
            {record.state === 'unknown' && !record.previous && check.checking ? (
                <Checking label={t('component.checkingStored')} />
            ) : record.state === 'unknown' && !record.previous && check.held ? (
                <CouldNotCheck text={t('component.checkHeld')} onRetry={() => void check.retry()} busy={catalogue.reading} />
            ) : (
            <RemoteGate
                remote={record}
                checking={t('component.checking')}
                failed={t('component.unknown')}
                onRetry={() => void check.retry()}
                busy={catalogue.reading}
            >
                {({ value: svc }) => (
                    <div className="space-y-6">
                        {want.facts && <Facts svc={svc} />}
                        {want.configs && svc && <ConfigFiles svc={svc} onSelectConfig={onSelectConfig} />}
                        {want.journal && <Journal unit={svc?.unit || serviceId} />}
                        {svc && <ComponentEmergency svc={svc} />}
                    </div>
                )}
            </RemoteGate>
            )}
        </div>
    );
}

// alpha.120 (D-043): the security emergency of Node.js, MariaDB and
// PostgreSQL, closed at the bottom of their own page (PHP's is on its own
// page). It left the Components list, where it looked like part of MariaDB.
// Node.js, MariaDB ve PostgreSQL'in güvenlik acil durumu, kendi sayfalarının altında.
function ComponentEmergency({ svc }: { svc: Component }) {
    const { t } = useI18n();
    const entry = EMERGENCY_COMPONENTS.find((item) => item.serviceId === svc.id);
    if (!entry || entry.component === 'php') return null;
    const copies = entry.component === 'node' ? (svc.instances ?? []).filter((i) => i.managed).map((i) => i.version) : [];
    const installed = svc.is_installed === true && (entry.component !== 'node' || copies.length > 0);
    return <SecurityEmergencySection component={entry.component} name={componentName(svc, t)} versions={copies} installed={installed} />;
}

function Card({ title, icon: Icon, right, children }: { title: string; icon: typeof Boxes; right?: React.ReactNode; children: React.ReactNode }) {
    return (
        <section className="rounded-2xl border border-border bg-surface">
            <header className="flex items-center gap-2 border-b border-border px-5 py-3">
                <Icon className="h-4 w-4 text-fg-muted" />
                <h2 className="text-sm font-semibold text-fg">{title}</h2>
                {right && <div className="ml-auto">{right}</div>}
            </header>
            <div className="p-5">{children}</div>
        </section>
    );
}

function Row({ label, children }: { label: string; children: React.ReactNode }) {
    return (
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 py-1.5">
            <dt className="w-40 shrink-0 text-xs uppercase tracking-wide text-fg-subtle">{label}</dt>
            <dd className="min-w-0 flex-1 text-sm text-fg">{children}</dd>
        </div>
    );
}

const Chip = ({ children }: { children: React.ReactNode }) => (
    <span className="mr-1.5 inline-block rounded bg-surface-2 px-1.5 py-0.5 font-mono text-xs text-fg-muted">{children}</span>
);

function Facts({ svc }: { svc: Component | null }) {
    const { t } = useI18n();
    if (!svc) return null;
    const kindLabel =
        svc.kind === 'service' ? t('component.kindService') : svc.kind === 'runtime' ? t('component.kindRuntime') : t('component.kindTool');
    const managed = (svc.instances ?? []).filter((i) => i.managed);
    return (
        <Card title={t('component.overview')} icon={Boxes}>
            <dl className="divide-y divide-border/60">
                <Row label={t('component.kind')}>{kindLabel}</Row>
                {/* The unit is the thing start/stop actually targets, and it is
                    not always the id (BIND's id is "bind", its unit "named").
                    Showing it makes that difference visible instead of puzzling.
                    Unit, başlat/durdur'un gerçekten hedeflediği şeydir ve her
                    zaman id değildir (BIND'in id'si "bind", unit'i "named").
                    Göstermek, bu farkı bulmaca olmaktan çıkarır. */}
                {svc.unit && <Row label={t('component.unit')}><Chip>{svc.unit}</Chip></Row>}
                {managed.length > 0 && (
                    <Row label={t('component.versions')}>
                        {managed.map((i) => (
                            <Chip key={i.unit || i.path || i.version}>{i.version || '—'}</Chip>
                        ))}
                    </Row>
                )}
                {svc.packages && svc.packages.length > 0 && (
                    <Row label={t('component.packages')}>
                        {svc.packages.map((p) => (
                            <Chip key={p}>{p}</Chip>
                        ))}
                    </Row>
                )}
                <Row label={t('component.ports')}>
                    {svc.ports && svc.ports.length > 0 ? (
                        svc.ports.map((p) => <Chip key={p}>{p}</Chip>)
                    ) : (
                        /* No ports is a real, reassuring answer — a local-only
                           component (redis, php-fpm) exposes nothing.
                           Port yok, gerçek ve rahatlatıcı bir cevaptır — yalnız
                           yerel bir bileşen (redis, php-fpm) hiçbir şey açmaz. */
                        <span className="text-fg-subtle">{t('component.portsNone')}</span>
                    )}
                </Row>
            </dl>
        </Card>
    );
}

function ConfigFiles({ svc, onSelectConfig }: { svc: Component; onSelectConfig?: (path: string) => void }) {
    const { t } = useI18n();
    const files = svc.config_files ?? [];
    return (
        <Card title={t('component.configFiles')} icon={FileText}>
            {files.length === 0 ? (
                <p className="text-sm text-fg-subtle">{t('component.configNone')}</p>
            ) : (
                <ul className="space-y-1">
                    {files.map((f) => (
                        <li key={f.path}>
                            <button
                                onClick={() => onSelectConfig?.(f.path)}
                                disabled={!onSelectConfig}
                                className="w-full rounded-lg px-2 py-1.5 text-left font-mono text-xs text-fg-muted transition-colors hover:bg-surface-2 hover:text-fg disabled:cursor-default disabled:hover:bg-transparent"
                            >
                                {f.path}
                                {f.is_managed && <span className="ml-2 rounded bg-primary/10 px-1.5 py-0.5 font-sans text-xs text-primary">{t('component.managed')}</span>}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

const decodeLogLines = (raw: unknown) => decodeListIn<string>(raw, 'lines');

function Journal({ unit }: { unit: string }) {
    const { t } = useI18n();
    const log = useRemote(`/api/v1/service/logs?unit=${encodeURIComponent(unit)}&lines=200`, decodeLogLines);
    const [filter, setFilter] = useState('');
    const needle = filter.trim().toLowerCase();
    // The server's own reason, when it gave one, under this screen's sentence.
    // Sunucu neden bildirdiyse, bu ekranın cümlesinin altında.
    const reason = log.remote.state === 'unknown' && (log.remote.reason.code || log.remote.reason.message)
        ? apiErrorText(log.remote.reason, t, 'component.logsFailed')
        : '';

    return (
        <Card
            title={t('component.logs')}
            icon={ScrollText}
            right={
                <div className="flex items-center gap-2">
                    <div className="relative">
                        <Search className="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-fg-subtle" />
                        <input
                            value={filter}
                            onChange={(e) => setFilter(e.target.value)}
                            placeholder={t('component.logsFilter')}
                            aria-label={t('component.logsFilter')}
                            className="field-sm rounded-lg border border-border bg-surface-2 py-1 pl-7 pr-2 text-xs text-fg placeholder:text-fg-subtle max-sm:min-h-11"
                        />
                    </div>
                    <button
                        type="button"
                        onClick={() => void log.retry()}
                        disabled={log.reading}
                        className="inline-flex items-center gap-1.5 rounded-lg border border-border-strong bg-surface px-2.5 py-1 text-xs font-medium text-fg transition-colors hover:bg-surface-2 disabled:opacity-50 max-sm:min-h-11"
                        data-touch-target="log-refresh"
                    >
                        <RefreshCw className={`h-3.5 w-3.5 ${log.reading ? 'animate-spin' : ''}`} />
                        {t('component.logsRefresh')}
                    </button>
                </div>
            }
        >
            {log.remote.state === 'loading' ? (
                <Checking label={t('component.logsChecking', { unit })} />
            ) : log.remote.state === 'unknown' && !log.remote.previous ? (
                <CouldNotCheck
                    text={(
                        <>
                            {t('component.logsUnknown', { unit })}
                            {reason && <span className="mt-1 block break-words text-xs text-fg-muted">{reason}</span>}
                        </>
                    )}
                    onRetry={() => void log.retry()}
                    busy={log.reading}
                />
            ) : (
                <RemoteGate
                    remote={log.remote}
                    checking={t('component.logsChecking', { unit })}
                    failed={t('component.logsUnknown', { unit })}
                    onRetry={() => void log.retry()}
                    busy={log.reading}
                >
                    {(shown) => {
                        const lines = needle ? shown.value.filter((line) => line.toLowerCase().includes(needle)) : shown.value;
                        if (shown.value.length === 0) {
                            return <KnownEmpty of={shown} icon={ScrollText} title={t('component.logsEmpty')} hint={t('component.logsEmptyHint', { unit })} />;
                        }
                        // Lines exist and none matches: that is about the
                        // filter, not about the log.
                        // Satır var ama hiçbiri eşleşmiyor: bu günlükle değil,
                        // süzgeçle ilgilidir.
                        if (lines.length === 0) {
                            return <p className="text-sm text-fg-muted">{t('component.logsNoMatch', { filter: filter.trim() })}</p>;
                        }
                        return (
                            <pre className="max-h-96 overflow-auto rounded-lg bg-surface-2 p-3 font-mono text-xs leading-relaxed text-fg-muted">
                                {lines.join('\n')}
                            </pre>
                        );
                    }}
                </RemoteGate>
            )}
        </Card>
    );
}
