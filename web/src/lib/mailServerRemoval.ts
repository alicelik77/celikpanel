import type { TranslationKey } from '../i18n/en';

// What removing the mail server deletes, said before the owner confirms
// (D-055 slice S2, fix round 1): its packages, its configuration folder,
// where the files the owner added there are kept, and how many messages
// wait in its queue (unknown when it could not be read, never zero).
// Shared by the Components removal dialog and the first setup's offer
// (D-055 amendment, 19 December 2026), so both say the same thing.
// Posta sunucusunu kaldırmanın sildikleri, sahip onaylamadan önce.
// Bileşenler'in kaldırma penceresi ile ilk kurulumun önerisi ortak kullanır.
export interface MailServerRemoval {
    server: 'exim';
    packages: string[];
    config_dir: string;
    kept_files_dir: string;
    queue_dir: string;
    queue_known: boolean;
    queued_messages: number;
}

const absolutePath = (value: unknown): value is string => typeof value === 'string' && value.startsWith('/') && value.length < 256;
const isStrings = (value: unknown): value is string[] => Array.isArray(value) && value.every((item) => typeof item === 'string');

// A malformed answer is no answer: the removal says "could not be read"
// rather than leave out what it deletes. undefined: the answer has no mail
// part; null: it has one that is malformed.
// Biçimi bozuk yanıt yanıt değildir; kaldırma, sildiğini atlamak yerine okunamadı der.
export function decodeMailServerRemoval(value: unknown): MailServerRemoval | undefined | null {
    if (value === undefined || value === null) return undefined;
    if (typeof value !== 'object') return null;
    const v = value as Record<string, unknown>;
    if (v.server !== 'exim' || !isStrings(v.packages) || v.packages.length === 0 || !absolutePath(v.config_dir) || !absolutePath(v.kept_files_dir)
        || !absolutePath(v.queue_dir) || typeof v.queue_known !== 'boolean') return null;
    const count = v.queued_messages ?? 0;
    if (typeof count !== 'number' || !Number.isInteger(count) || count < 0) return null;
    return {
        server: 'exim', packages: v.packages, config_dir: v.config_dir, kept_files_dir: v.kept_files_dir, queue_dir: v.queue_dir,
        queue_known: v.queue_known, queued_messages: v.queue_known ? count : 0,
    };
}

// The queue sentence by what was read.
// Okunana göre kuyruk cümlesi.
export function mailQueueSentence(facts: MailServerRemoval): TranslationKey {
    if (!facts.queue_known) return 'services.removal.removed.mailQueueUnknown';
    if (facts.queued_messages === 0) return 'services.removal.removed.mailQueueEmpty';
    return facts.queued_messages === 1 ? 'services.removal.removed.mailQueueOne' : 'services.removal.removed.mailQueueCount';
}

// The words the mail server's removal sentences fill in.
// Posta sunucusu kaldırma cümlelerinin doldurduğu sözcükler.
export function mailServerVars(facts: MailServerRemoval | undefined): Record<string, string | number> {
    return facts ? { folder: facts.config_dir, kept: facts.kept_files_dir, queue: facts.queue_dir, count: facts.queued_messages } : {};
}

// What the first setup needs from the removal preview of the mail server
// (GET /api/v1/service/removal-impact): the facts above, whether the
// Panel would refuse the removal, and the packages the package manager
// would also take (the reason it refuses; Debian's bsd-mailx needs a mail
// server). Read only from the package manager's own simulation: while that
// was not checked (busy, unknown) nothing is shown as known and the removal
// stays closed. Anything else in the answer is the Components dialog's.
// İlk kurulumun kaldırma önizlemesinden aldığı: yukarıdaki bilgiler,
// Panel'in kaldırmayı reddedip reddetmeyeceği ve paket yöneticisinin
// birlikte götüreceği paketler. Paket yöneticisinin benzetimi denetlenmediyse
// hiçbir şey bilinen gibi gösterilmez ve kaldırma kapalı kalır.
export interface SetupMailRemovalPreview {
    facts: MailServerRemoval;
    refused: boolean;
    others: string[];
    /** What goes with it on this confirmation (the Agent's own list; the setup has words for bsd-mailx only). */
    also: string[];
    /** Every package the removal deletes, as the package manager's checked simulation names them (the purge's own list). */
    remove: string[];
    /** Those in remove beyond Exim's own and what goes on the confirmation: installed automatically for them, used by nothing else. */
    unused: string[];
    /**
     * What the package manager would INSTALL (19 Dec 2026), never a removal: installs are the packages, neededBy the installed
     * packages it would install them for (empty when its answer named none). Any install refuses the removal.
     */
    installs: string[];
    neededBy: string[];
}

// The packages the setup's dialog can name and send as confirmed (the ruling
// of 19 December 2026): Debian's bsd-mailx, the terminal's mail command. Any
// other package the Agent would take along keeps Confirm closed here.
// Kurulum penceresinin adını söyleyip onaylı gönderebildiği paket: bsd-mailx.
const SETUP_TAKES_ALONG = ['bsd-mailx'];

// A package name as the package manager writes it: only such a name goes into the command the window shows.
const PACKAGE_NAME = /^[a-z0-9][a-z0-9+.-]{0,127}$/;

const strings = (value: unknown): string[] => Array.isArray(value) ? value.filter((name): name is string => typeof name === 'string' && name !== '') : [];

export function decodeSetupMailRemovalPreview(value: unknown): SetupMailRemovalPreview | null {
    if (!value || typeof value !== 'object') return null;
    const v = value as Record<string, unknown>;
    if (v.removal !== 'packages' && v.removal !== 'unsupported') return null;
    const facts = decodeMailServerRemoval(v.mail_server_removal);
    if (!facts) return null;
    const hosted = v.hosted as { blocks_removal?: unknown; count?: unknown } | null | undefined;
    const simulation = v.simulation as { state?: unknown; refuses?: unknown; refuses_confirmed?: unknown; collateral?: unknown; confirm_removals?: unknown; remove?: unknown } | null | undefined;
    if (v.removal === 'packages' && (!simulation || simulation.state !== 'checked')) return null;
    // What the purge deletes is the simulation's own list (E1 fix round 2):
    // without it, or with a malformed or empty one, there is no answer and
    // the removal stays closed rather than name less than it deletes.
    const remove = v.removal === 'packages' ? simulation?.remove : [];
    if (!isStrings(remove) || remove.some((name) => name === '') || (v.removal === 'packages' && remove.length === 0)) return null;
    const items = simulation && Array.isArray(simulation.collateral)
        ? simulation.collateral.filter((item): item is { package?: unknown; reason?: unknown; needed_by?: unknown } => Boolean(item) && typeof item === 'object')
        : [];
    // What it would install is said as an install, never as a package it would remove (19 Dec 2026).
    const installing = items.filter((item) => item.reason === 'would_install');
    const installs = strings(installing.map((item) => item.package));
    const neededBy = [...new Set(installing.flatMap((item) => strings(item.needed_by)).filter((name) => PACKAGE_NAME.test(name)))];
    const named = strings(items.filter((item) => item.reason !== 'would_install').map((item) => item.package));
    // Taken along only when the Panel names it as such, it is in the
    // collateral, and this screen has words for it.
    const also = strings(simulation?.confirm_removals).filter((name) => SETUP_TAKES_ALONG.includes(name) && named.includes(name));
    const others = named.filter((name) => !also.includes(name));
    const plan = v.plan as { blockers?: unknown; together?: unknown } | null | undefined;
    const refused = v.removal === 'unsupported'
        || Boolean(hosted && hosted.blocks_removal === true && typeof hosted.count === 'number' && hosted.count > 0)
        // With packages taken along, the Panel's answer for a removal that confirms exactly them.
        || Boolean(simulation && (also.length > 0 ? simulation.refuses_confirmed !== false : simulation.refuses === true))
        // Something that would go with it is the Components page's removal, not the setup's.
        || Boolean(plan && ((Array.isArray(plan.blockers) && plan.blockers.length > 0) || (Array.isArray(plan.together) && plan.together.length > 0)));
    const base = (name: string) => name.split(':')[0];
    const unused = remove.filter((name) => !facts.packages.includes(base(name)) && !also.includes(base(name)));
    return { facts, refused: refused || others.length > 0 || installs.length > 0, others, also, remove, unused, installs, neededBy };
}
