import { useCallback, useEffect, useRef, useState } from 'react';
import { readApiError, type ApiError } from './apiError';

// What a screen knows about something it reads from the server. The rule every
// screen follows from 9 Oct 2026 (D-024): NO NEGATIVE UI UNLESS KNOWN.
//
//   - loading: not known yet. The screen says it is checking. It shows no
//              "missing", "not ready", "none", "off" and no empty list, and it
//              offers no save or delete that depends on the answer.
//   - known:   the server answered and the answer was understood. Only now may
//              a screen say something is missing or empty, or build a save.
//   - unknown: the read failed, was refused, or could not be understood. The
//              screen says it could not check and offers Retry. If an earlier
//              answer exists it stays visible, marked as the earlier answer.
//
// A failed read is never turned into a value. There is no default here: not an
// empty list, not `null`, not `false`.
//
// `status` is the HTTP status of a refusal the server really sent. It is absent
// when no answer arrived or the answer was not the contract. A screen may read
// one meaning from it and only where the server defines one: "no such record"
// (404) for a record addressed by its exact identity.
//
// Bir ekranın sunucudan okuduğu şey hakkında bildiği. 9 Eki 2026'dan beri her
// ekranın uyduğu kural (D-024): BİLİNMEDEN OLUMSUZ ARAYÜZ YOK. Yükleniyor:
// henüz bilinmiyor, ekran kontrol ettiğini söyler. Biliniyor: ancak şimdi
// "eksik" ya da "boş" denebilir ve kayıt kurulabilir. Bilinmiyor: okuma
// başarısız; ekran kontrol edemediğini söyler ve Tekrar dene sunar. Başarısız
// okuma hiçbir zaman bir değere çevrilmez; burada varsayılan yoktur.
export type Remote<T> =
    | { state: 'loading' }
    | { state: 'known'; value: T; observedAt: number }
    | { state: 'unknown'; reason: ApiError; status?: number; previous?: Observed<T> };

/** A value the server really sent, and when it was read. */
export interface Observed<T> {
    value: T;
    observedAt: number;
}

export type Known<T> = Extract<Remote<T>, { state: 'known' }>;
export type Settled<T> = Exclude<Remote<T>, { state: 'loading' }>;

/**
 * Turns the raw JSON answer into the value a screen uses, or throws when the
 * answer is not the contract. A throw is "unknown"; it must not be replaced by
 * a default inside the decoder.
 */
export type Decode<T> = (raw: unknown) => T;

export const LOADING: { state: 'loading' } = Object.freeze({ state: 'loading' });

// The last answer the server really gave, whatever happened since.
// Sunucunun gerçekten verdiği son yanıt.
export function lastKnown<T>(remote: Remote<T>): Observed<T> | undefined {
    if (remote.state === 'known') return { value: remote.value, observedAt: remote.observedAt };
    return remote.state === 'unknown' ? remote.previous : undefined;
}

// readRemote never throws: a refused, failed, dropped or malformed answer is
// unknown, carrying the earlier answer when the caller had one.
// readRemote hata fırlatmaz: reddedilen, başarısız ya da bozuk yanıt
// bilinmeyendir; çağıranın önceki yanıtı varsa onu taşır.
export async function readRemote<T>(
    url: string,
    decode: Decode<T>,
    earlier?: Remote<T>,
    init?: RequestInit,
    ask: (url: string) => Promise<Response> = (address) => (init ? fetch(address, init) : fetch(address)),
): Promise<Settled<T>> {
    const previous = earlier && lastKnown(earlier);
    const failed = (reason: ApiError, status?: number): Settled<T> => ({
        state: 'unknown',
        reason,
        ...(status === undefined ? {} : { status }),
        ...(previous ? { previous } : {}),
    });
    try {
        const res = await ask(url);
        if (!res.ok) return failed(await readApiError(res), res.status);
        return { state: 'known', value: decode(await res.json()), observedAt: Date.now() };
    } catch {
        return failed({ message: '' });
    }
}

// mapRemote reads one fact out of an answer without changing what is known
// about it: loading stays loading, unknown stays unknown.
// mapRemote, bir yanıttan tek olguyu, onun hakkında bilineni değiştirmeden
// okur: yükleniyor yükleniyor kalır, bilinmeyen bilinmeyen kalır.
export function mapRemote<T, U>(remote: Remote<T>, pick: (value: T) => U): Remote<U> {
    if (remote.state === 'loading') return remote;
    if (remote.state === 'known') return { state: 'known', value: pick(remote.value), observedAt: remote.observedAt };
    const { previous, ...rest } = remote;
    return previous
        ? { ...rest, previous: { value: pick(previous.value), observedAt: previous.observedAt } }
        : rest;
}

// decodeList is the decoder of an endpoint that answers with a list. A Go
// handler encodes a list it never appended to as `null`; that is the server
// saying "none", so it is the one non-array accepted. Anything else is not the
// contract and is unknown.
// decodeList, liste döndüren uç noktanın çözücüsüdür. Go, hiç eklenmemiş bir
// listeyi `null` olarak yazar; bu sunucunun "yok" demesidir. Başka her şey
// sözleşme değildir ve bilinmeyendir.
export function decodeList<T>(raw: unknown): T[] {
    if (raw === null) return [];
    if (!Array.isArray(raw)) throw new Error('list');
    return raw as T[];
}

// decodeListIn is decodeList for an endpoint that answers `{field: [...]}`. An
// answer without the field is not "none": it is not the contract.
// decodeListIn, `{alan: [...]}` yanıtlayan uç nokta içindir. Alanı taşımayan
// yanıt "yok" değildir; sözleşme değildir.
export function decodeListIn<T>(raw: unknown, field: string): T[] {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw) || !(field in raw)) throw new Error('shape');
    return decodeList<T>((raw as Record<string, unknown>)[field]);
}

// countText is how a count beside a tab, a title or a card is written: the
// number once it is known, "…" while it is read and "–" when it could not be
// read. An earlier answer, when there is one, is still the number: a badge is
// not where a failed refresh is announced.
// countText, bir sekmenin, başlığın ya da kartın yanındaki sayının yazılışıdır:
// bilinince sayı, okunurken "…", okunamayınca "–".
export function countText(remote: Remote<number>): string {
    if (remote.state === 'known') return String(remote.value);
    if (remote.state === 'loading') return '…';
    return remote.previous ? String(remote.previous.value) : '–';
}

// What a control that depends on a server fact may do. `blocked` carries the
// reason and can only be built from a known value, so a screen cannot show a
// requirement as unmet before the answer exists.
// Sunucudaki bir olguya bağlı denetimin yapabileceği. `blocked` yalnız bilinen
// bir değerden kurulabilir.
export type Gate<R> =
    | { state: 'checking' }
    | { state: 'unknown' }
    | { state: 'open' }
    | { state: 'blocked'; reason: R };

export function gateOn<T, R>(remote: Remote<T>, blockedBy: (value: T) => R | null): Gate<R> {
    if (remote.state === 'loading') return { state: 'checking' };
    if (remote.state === 'unknown') return { state: 'unknown' };
    const reason = blockedBy(remote.value);
    return reason === null ? { state: 'open' } : { state: 'blocked', reason };
}

// --- One read per resource -------------------------------------------------
//
// Every component that reads the same address while another one is showing it
// shares that one answer and that one request: a dialog opened over a page
// does not ask again for what the page has, and two panels mounted together
// cause one request. The entry lives exactly as long as something on screen
// reads it; when the last reader leaves, the answer is dropped, so a later
// visit, or another signed-in user, never starts from an old one.
//
// Aynı adresi okuyan her bileşen, bir başkası onu gösterirken o tek yanıtı ve
// o tek isteği paylaşır. Kayıt, ekranda onu okuyan bir şey olduğu sürece
// yaşar; son okuyan ayrılınca yanıt bırakılır.
interface View<T> {
    remote: Remote<T>;
    reading: boolean;
}

interface Entry<T> {
    view: View<T>;
    decode: Decode<T>;
    init?: RequestInit;
    joined: boolean;
    watchers: Set<() => void>;
    run: number;
    inflight: Promise<Settled<T>> | null;
}

const entries = new Map<string, Entry<unknown>>();

// --- One request also with a reader outside the store ----------------------
//
// The sidebar's component count is no mounted reader of a page's address: it
// asks once and keeps a number. While its request is on the way, a page that
// opens takes the same answer instead of asking again, and the other way
// round (25 December 2026: a component's page asked for the list three times
// on a slow server). Only a request on the way is shared, never an answer
// that has arrived, so nobody is given an old one; a retry, and everything a
// change invalidates, asks anew.
// Yalnız yoldaki istek paylaşılır; gelmiş yanıt asla paylaşılmaz.
const onTheWay = new Map<string, Promise<Response>>();

export function fetchJoined(url: string): Promise<Response> {
    let request = onTheWay.get(url);
    if (!request) {
        const sent = fetch(url);
        const arrived = () => { if (onTheWay.get(url) === sent) onTheWay.delete(url); };
        sent.then(arrived, arrived);
        onTheWay.set(url, sent);
        request = sent;
    }
    return request.then((response) => response.clone());
}

// The records of the stored component scan, alone: what a page about one
// component and the sidebar's count need. The whole answer of
// /api/v1/managed-services also proves the DNS program for the mail bundles,
// which takes seconds on a slow server; only the pages that offer those read
// it. It stands here because both of its readers ask through this module.
// Kayıtlı taramanın yalnız bileşen kayıtları; DNS kanıtını beklemez.
export const COMPONENT_RECORDS_URL = '/api/v1/managed-services?view=records';

const IDLE: View<never> = { remote: LOADING, reading: false };

function publish<T>(entry: Entry<T>, view: View<T>) {
    entry.view = view;
    for (const watch of [...entry.watchers]) watch();
}

function read<T>(url: string, entry: Entry<T>, replace: boolean): Promise<Settled<T>> {
    if (entry.inflight && !replace) return entry.inflight;
    const run = ++entry.run;
    if (replace) onTheWay.delete(url);
    publish(entry, { remote: entry.view.remote, reading: true });
    const pending: Promise<Settled<T>> = readRemote(url, entry.decode, entry.view.remote, entry.init, entry.joined ? fetchJoined : undefined).then((next) => {
        // A read that was replaced, or whose readers have all left, changes
        // nothing: the newer read is the answer.
        // Yerini yenisine bırakan ya da okuyanı kalmayan okuma hiçbir şeyi
        // değiştirmez.
        if (entry.run !== run) return entry.inflight ?? next;
        entry.inflight = null;
        if (entries.get(url) === entry) publish(entry, { remote: next, reading: false });
        return next;
    });
    entry.inflight = pending;
    return pending;
}

export interface RemoteHandle<T> {
    remote: Remote<T>;
    /** A read is in flight: the first one, a retry or a refresh. */
    reading: boolean;
    /**
     * Reads again and replaces any read in flight, so it is also what a screen
     * calls after its own change. The value on screen stays until the answer
     * arrives. It only reads; it never throws.
     */
    retry: () => Promise<Remote<T>>;
}

export interface RemoteOptions {
    /**
     * How long an answer another mounted reader already holds is used without
     * asking again, in milliseconds. Default 0: a late reader shows that answer
     * at once and refreshes it behind the screen.
     */
    freshFor?: number;
    init?: RequestInit;
    /** Shares a request on the way with `fetchJoined`; not for an address read with `init`. */
    joined?: boolean;
}

// useRemote reads `url` and reports the three states. `decode` must be the
// same module-level function for every reader of one address. A null address
// reads nothing and stays `loading`; a caller that passes null must not draw
// from the handle.
// useRemote `url`i okur ve üç durumu bildirir. Bir adresi okuyan herkes aynı
// `decode` işlevini verir. null adres hiçbir şey okumaz.
export function useRemote<T>(url: string | null, decode: Decode<T>, options: RemoteOptions = {}): RemoteHandle<T> {
    const { freshFor = 0, init, joined = false } = options;
    const [held, setHeld] = useState<{ url: string | null; view: View<T> }>(() => ({ url, view: shown<T>(url) }));

    useEffect(() => {
        if (url === null) return;
        let entry = entries.get(url) as Entry<T> | undefined;
        if (!entry) {
            entry = { view: IDLE, decode, init, joined, watchers: new Set(), run: 0, inflight: null };
            entries.set(url, entry as Entry<unknown>);
        }
        const mine = entry;
        const watch = () => setHeld({ url, view: mine.view });
        mine.watchers.add(watch);
        const current = mine.view.remote;
        const fresh = current.state === 'known' && Date.now() - current.observedAt <= freshFor;
        if (!mine.inflight && !fresh) void read(url, mine, false);
        watch();
        return () => {
            mine.watchers.delete(watch);
            if (mine.watchers.size === 0 && entries.get(url) === mine) {
                entries.delete(url);
                // Whoever opens the page again asks again: a request that hangs is
                // not handed on.
                onTheWay.delete(url);
            }
        };
        // `decode`, `init` and `freshFor` belong to the address, not to a render,
        // so only a new address starts a new subscription.
    }, [url]);

    const retry = useCallback((): Promise<Remote<T>> => {
        const entry = url === null ? undefined : (entries.get(url) as Entry<T> | undefined);
        return entry ? read(url as string, entry, true) : Promise.resolve<Remote<T>>(LOADING);
    }, [url]);

    // A render for another address than the one held shows what is known about
    // the new address, never the old address's answer for one frame.
    // Tutulandan başka bir adres için çizim, eski adresin yanıtını bir kare
    // bile göstermez.
    const view = held.url === url ? held.view : shown<T>(url);
    return { remote: view.remote, reading: view.reading, retry };
}

// refreshRemote reads `url` again for whoever is showing it, called by code
// that is not itself a reader of it: a tracker that has just seen a change
// finish tells the screens that show what it changed, so none of them goes on
// showing the answer from before the change until its own next read. It only
// reads. The value on screen stays until the new answer arrives, and a failed
// read keeps it as the earlier answer. With no reader on screen there is
// nothing to refresh and nothing is requested.
// refreshRemote, `url`i onu gösterenler için yeniden okur; onu kendisi okumayan
// kod çağırır: bir değişikliğin bittiğini gören izleyici, değişeni gösteren
// ekranlara haber verir. Yalnız okur. Ekranda okuyan yoksa istek gönderilmez.
export function refreshRemote(url: string): void {
    const entry = entries.get(url);
    if (entry) void read(url, entry, true);
}

// --- An answer the server is still checking again (alpha.127) ---------------
//
// A slow proof (the DNS pair, a main DNS server) is served as its last
// verified answer while the server checks it again behind the screen; the
// answer then says `rechecking`. The screen shows it at once and reads again
// shortly, only while the tab is visible and at most RECHECK_READS times, so
// the newer answer replaces it without a page refresh. It only reads: a
// reread can never repeat a change, and the server runs one check however
// often it is asked.
// Sunucu yavas bir kaniti arkada yeniden kontrol ederken son dogrulanmis yanit
// gelir (`rechecking`); ekran onu hemen gosterir ve kisa sure sonra yeniden
// okur. Yalniz okur; hicbir degisikligi tekrarlamaz.
export const RECHECK_READ_MS = 4_000;
export const RECHECK_READS = 6;

// `answerAt` is when the shown answer arrived: each new answer that is still
// rechecking schedules the next read.
export function useRereadWhileRechecking(rechecking: boolean, answerAt: number | undefined, reread: () => void): void {
    const rereads = useRef(0);
    const latest = useRef(reread);
    latest.current = reread;
    useEffect(() => {
        if (!rechecking) {
            rereads.current = 0;
            return;
        }
        if (rereads.current >= RECHECK_READS) return;
        const timer = window.setTimeout(() => {
            if (document.visibilityState !== 'visible') return;
            rereads.current += 1;
            latest.current();
        }, RECHECK_READ_MS);
        return () => window.clearTimeout(timer);
    }, [rechecking, answerAt]);
}

// --- Reads named by what they show (alpha.114) ------------------------------
//
// The owner's rule of 31 Oct 2026: no change may need a page refresh. A change
// names what it changed, and every read on screen that shows that thing reads
// again: the list it was made on, the counters in the navigation, the
// dashboard cards, the DNS overview. The screen that made the change does not
// have to know who else shows its data.
//
// `invalidate` only reads. It never sends a change, so a poll or a retry that
// calls it can never repeat one. A read with nobody on screen is not asked.
//
// Sahibin 31 Eki 2026 kuralı: hiçbir değişiklik sayfa yenilemesi istemez. Bir
// değişiklik neyi değiştirdiğini adlandırır; ekranda onu gösteren her okuma
// yeniden okur. `invalidate` yalnız okur, hiçbir değişikliği tekrarlamaz.
export type ReadKey =
    | 'domains'
    | 'dns'
    | 'components'
    | 'mail'
    | 'databases'
    | 'users'
    | 'plans'
    | 'team'
    | 'suspension'
    | 'transfers'
    // alpha.117 (D-042): an account's or a plan's rights, the administrator's
    // offer, the notices; also what the rights decide on other screens (the
    // domain tabs, the choosers, My plan).
    | 'rights'
    // alpha.118: remote backup destinations, schedules and a site's remote
    // copies (its overview and the list at a destination).
    | 'remoteBackups';

// The addresses each name covers. A domain is also counted on the dashboard,
// in the plan usage and in the DNS overview; a mailbox in the dashboard and in
// the plan usage; and so on. Addresses only: a screen that reads with its own
// fetch subscribes with `useInvalidation`.
// Her adın kapsadığı adresler.
const SUBSCRIPTION_USAGE = /^\/api\/v1\/(subscriptions|my\/subscription)(\?|$)/;
const DASHBOARD = /^\/api\/v1\/dashboard(\?|$)/;
const DNS_OVERVIEW = /^\/api\/v1\/dns\/overview(\?|$)/;
const READ_KEY_ADDRESSES: Record<ReadKey, readonly RegExp[]> = {
    domains: [
        /^\/api\/v1\/domains(\?|$)/,
        /^\/api\/v1\/dns\/infrastructure-zones(\?|$)/,
        DNS_OVERVIEW, DASHBOARD, SUBSCRIPTION_USAGE,
    ],
    dns: [
        /^\/api\/v1\/dns\/infrastructure-zones/,
        /^\/api\/v1\/domains\/\d+\/(dns|dnssec|connection|mail\/auth|mail\/health)(\/|\?|$)/,
        DNS_OVERVIEW,
    ],
    components: [
        /^\/api\/v1\/managed-services(\?|$)/,
        /^\/api\/v1\/hosting\/capabilities(\?|$)/,
        /^\/api\/v1\/service\//,
        /^\/api\/v1\/firewall(\?|$)/,
        // The vendor repository, its lane and confinement, and the versions the
        // owner offers sit beside the component they belong to.
        // Üretici deposu, hattı, kapsaması ve sunulan sürümler bileşenin yanındadır.
        /^\/api\/v1\/repo(\/|\?|$)/,
        /^\/api\/v1\/offered-versions(\?|$)/,
        // Whether the outgoing mail limiter is installed (24 Dec 2026).
        /^\/api\/v1\/mail\/outgoing(\?|$)/,
        DNS_OVERVIEW, DASHBOARD,
    ],
    mail: [
        /^\/api\/v1\/domains\/\d+\/mail\//,
        /^\/api\/v1\/mail\/remote(\?|$)/,
        /^\/api\/v1\/dovecot\/stats(\?|$)/,
        DNS_OVERVIEW, DASHBOARD, SUBSCRIPTION_USAGE,
    ],
    databases: [
        /^\/api\/v1\/database-servers(\/|\?|$)/,
        /^\/api\/v1\/domains\/\d+\/databases(\?|$)/,
        /^\/api\/v1\/databases(\/|\?|$)/,
        DASHBOARD, SUBSCRIPTION_USAGE,
    ],
    users: [/^\/api\/v1\/users(\/|\?|$)/, /^\/api\/v1\/invitations(\?|$)/, SUBSCRIPTION_USAGE],
    plans: [/^\/api\/v1\/plans(\/|\?|$)/, /^\/api\/v1\/users(\?|$)/, SUBSCRIPTION_USAGE],
    team: [/^\/api\/v1\/team-members/, /^\/api\/v1\/invitations(\?|$)/],
    // Subscription suspension (2 Nov 2026): an account's and a subscription's
    // own reads, and the list of what is deletable.
    suspension: [/^\/api\/v1\/(users|subscriptions)\/\d+\/suspension(\?|$)/, /^\/api\/v1\/suspensions\/deletable(\?|$)/],
    // A transfer changes owners, usage and the requests (alpha.117).
    transfers: [/^\/api\/v1\/transfer-requests(\?|$)/, /^\/api\/v1\/users(\?|$)/, SUBSCRIPTION_USAGE],
    rights: [
        /^\/api\/v1\/rights\//,
        /^\/api\/v1\/subscriptions\/\d+\/rights(\/|\?|$)/,
        /^\/api\/v1\/users(\/\d+\/rights)?(\/|\?|$)/,
        /^\/api\/v1\/reseller-plans(\/|\?|$)/,
        /^\/api\/v1\/plans(\/|\?|$)/,
        /^\/api\/v1\/offered-versions(\?|$)/,
        /^\/api\/v1\/hosting\/capabilities(\?|$)/,
        /^\/api\/v1\/domains(\?|$)/,
        // alpha.118 (D-044): traffic and disk notices and the measurement status.
        /^\/api\/v1\/usage(-notices|\/)/,
        SUBSCRIPTION_USAGE,
    ],
    remoteBackups: [/^\/api\/v1\/remote-backup\//, /^\/api\/v1\/domains\/\d+\/backups\/remote(\/|\?|$)/],
};

/** The read addresses a name covers; exported for tests and audits. */
export function readKeyCovers(key: ReadKey, url: string): boolean {
    return READ_KEY_ADDRESSES[key].some((pattern) => pattern.test(url));
}

// The answer of `url` as the server sent it, or `null` when the read failed,
// was refused or could not be understood: "unknown", so a caller that keeps its
// own copy leaves what is on screen as it is. For a screen that is told by
// `useInvalidation` that its data changed; it only reads.
// `url`nin sunucunun gönderdiği yanıtı; okunamadıysa `null` ("bilinmiyor").
export async function readQuietly(url: string): Promise<unknown | null> {
    const read = await readRemote<unknown>(url, (raw) => raw);
    return read.state === 'known' ? read.value : null;
}

const invalidationListeners = new Map<ReadKey, Set<() => void>>();

// invalidate reads again, for whoever is showing it, every mounted read that a
// name covers, and tells the screens that subscribed to a name with their own
// read. It returns the addresses it asked again (for tests).
// invalidate, adın kapsadığı ve ekranda okunan her adresi yeniden okur.
export function invalidate(...keys: ReadKey[]): string[] {
    const asked: string[] = [];
    // An answer asked for before the change is nobody's answer after it.
    for (const url of [...onTheWay.keys()]) {
        if (keys.some((key) => readKeyCovers(key, url))) onTheWay.delete(url);
    }
    for (const [url, entry] of [...entries]) {
        if (keys.some((key) => readKeyCovers(key, url))) {
            asked.push(url);
            void read(url, entry, true);
        }
    }
    const told = new Set<() => void>();
    for (const key of keys) {
        for (const listener of invalidationListeners.get(key) ?? []) told.add(listener);
    }
    for (const listener of told) listener();
    return asked;
}

// afterInvalidation waits for the read that `invalidate` just started for
// `url`, so the screen that made the change shows the new state before it
// says it is done, without asking a second time.
// Değişikliği yapan ekran, ikinci kez sormadan yeni durumu bekler.
export async function afterInvalidation(url: string): Promise<void> {
    await entries.get(url)?.inflight;
}

// useInvalidation lets a screen that reads with its own request hear a name:
// `reread` must only read.
// useInvalidation, kendi isteğiyle okuyan ekranın bir adı duymasını sağlar;
// `reread` yalnız okumalıdır.
export function useInvalidation(keys: readonly ReadKey[], reread: () => void): void {
    const latest = useRef(reread);
    latest.current = reread;
    const signature = keys.join(',');
    useEffect(() => {
        const listener = () => latest.current();
        const names = signature.split(',') as ReadKey[];
        for (const key of names) {
            let set = invalidationListeners.get(key);
            if (!set) { set = new Set(); invalidationListeners.set(key, set); }
            set.add(listener);
        }
        return () => {
            for (const key of names) invalidationListeners.get(key)?.delete(listener);
        };
    }, [signature]);
}

// useRefreshEvery reads `handle` again every `ms` while the screen is mounted.
// It only reads. It does not ask while a read is still on its way, so a slow
// server is never asked faster than it answers and an answer is never thrown
// away for a newer question. A read that fails keeps the earlier answer
// (`unknown` with `previous`): the screen marks it once, calmly, and the next
// tick asks again; a poll never raises an error by itself and never starts a
// change.
// useRefreshEvery, ekran bağlıyken `handle`ı her `ms`de yeniden okur. Yalnız
// okur. Yoldaki okuma bitmeden sormaz. Başarısız okuma önceki yanıtı korur;
// ekran bunu bir kez, sakince işaretler. Yoklama hiçbir değişiklik başlatmaz.
export function useRefreshEvery(handle: RemoteHandle<unknown>, ms: number, enabled = true): void {
    const latest = useRef(handle);
    latest.current = handle;
    useEffect(() => {
        if (!enabled) return;
        const timer = setInterval(() => {
            if (!latest.current.reading) void latest.current.retry();
        }, ms);
        return () => clearInterval(timer);
    }, [ms, enabled]);
}

function shown<T>(url: string | null): View<T> {
    const entry = url === null ? undefined : (entries.get(url) as Entry<T> | undefined);
    return entry ? entry.view : IDLE;
}
