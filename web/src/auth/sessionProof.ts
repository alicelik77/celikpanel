/**
 * The sign-in proof (security lane A2, slice S1, 29 November 2026; cmd/panel/signin_proof.go).
 *
 * A browser sends the panel's session cookie to every website or service on the panel's host name. The panel
 * therefore hands this page a second value at every sign-in, the sign-in proof, in the X-CelikPanel-Session-Proof
 * header of the sign-in's answer. Only this page keeps it (the panel origin's local storage: scheme, host and port),
 * and it goes with every request of this page to the panel's own /api/: a cookie another service planted does not
 * belong to this page's proof, so the panel refuses it before anything is done.
 *
 * Imported first by main.tsx, so `window.fetch` is wrapped at module load, before any read of the page (the global
 * 401 watch in App.tsx then wraps this one):
 * - the header goes only to same-origin /api/ requests, always: the stored proof, or `absent` when none is held (the
 *   panel requires it since slice S2);
 * - a proof in any same-origin /api/ answer is stored (a sign-in, its second step, a two-factor change, "Log in as",
 *   Return); it is deleted only by this page's own sign-out and replaced by the next sign-in, never on a 401 (a 401
 *   a planted cookie caused must not make the page send no proof);
 * - something on the way between this browser and the panel that removes the header, from an answer that gives a
 *   session or from this page's requests, leaves a session this page cannot use: the page ends it and the sign-in page
 *   says why (sessionProofNotDelivered) on every load until the panel's own access check answers a request that
 *   carried the proof;
 * - a refusal for the proof while another tab replaced it is sent once more with the new one (the panel refused it
 *   before any handler ran, so nothing runs twice); a body that cannot be sent twice (a stream, a Request's own
 *   body) is not;
 * - storage blocked (hardened browser modes): the proof lives in memory for this tab, and the sign-in page says so on
 *   each load: a reload, a new tab and the update page's own reload each ask for one sign-in. Every access to storage
 *   is inside try/catch.
 * The module is on the critical boot path (scripts/check-bundle-budget.mjs), so it is kept small.
 *
 * Giriş kanıtı: panel her girişte bu sayfaya ikinci bir değer verir; yalnız bu sayfa saklar ve panelin /api/ isteklerine
 * başlıkla ekler. Başka bir hizmetin koyduğu çerez bu kanıta ait olmadığı için reddedilir.
 */

const HEADER = 'X-CelikPanel-Session-Proof';
const KEY = 'celikpanel.signin-proof';
const FORM = /^[0-9a-f]{64}$/;
/** The refusals the panel makes for the proof itself, before any handler ran: SIGNIN_PROOF_MISMATCH,
 * SIGNIN_PROOF_MISSING, SIGNIN_FROM_BEFORE_UPDATE (cmd/panel/signin_proof.go). */
const REFUSALS = /^SIGNIN_(PROOF|FROM)_/;

/** Set while the proof does not get through between this browser and the panel: why (ProofLost). */
const LOST = KEY + '.lost';
/** The answers that give this browser a new session: a sign-in, its second step, "Log in as", Return, the three
 * two-factor changes (cmd/panel issueSessionCookie). Pinned against the panel's own list by tests. */
const SESSION = /^\/api\/v1\/(auth\/(login(\/totp)?|unimpersonate|2fa\/(setup|enable|disable))|users\/\d+\/impersonate)$/;
/** The page's own access check (auth/usePanelSession.ts): answered for a request that carried the proof, the proof got
 * through both ways. */
const CHECK = /^\/api\/v1\/(auth\/me|panel\/availability)$/;

/**
 * Why this browser cannot use the panel (auth/signinRefusal.ts): the proof is removed on the way
 * (`proofNotDelivered`); the same, and it happened to the answer that turned two-factor authentication on, so that
 * change was applied and its recovery codes were never shown (`proofTwoFactorOn`).
 */
export type ProofLost = 'proofNotDelivered' | 'proofTwoFactorOn';
const TWO_FACTOR_ON: ProofLost = 'proofTwoFactorOn';

let memory: string | null = null;
let lostInMemory: ProofLost | null = null;
let blocked = false;
let told = false;

// Writes key (null deletes it). Storage that cannot be written holds nothing for this tab from then on.
function store(key: string, value: string | null): void {
    if (!blocked) {
        try {
            if (value) localStorage.setItem(key, value);
            else localStorage.removeItem(key);
        } catch {
            blocked = true;
        }
    }
}

// The value under key; undefined when storage cannot be read (it holds nothing for this tab from then on).
function read(key: string): string | null | undefined {
    if (!blocked) {
        try {
            return localStorage.getItem(key);
        } catch {
            blocked = true;
        }
    }
}

function keep(value: string | null): void {
    memory = value;
    store(KEY, value);
}

function mark(lost: ProofLost | null): void {
    lostInMemory = lost;
    store(LOST, lost);
}

/**
 * Why this browser cannot use the panel, or null. The panel requires the proof (slice S2), so a session whose proof
 * does not get through cannot be used from here: the page ended it and the sign-in page says why on every load,
 * instead of signing in for ever. Cleared only when the panel's own access check answers a request that carried the
 * stored proof: a sign-in alone does not clear it (its answer can carry the proof while this page's requests lose
 * it), so the reason stays readable until a sign-in really works.
 */
export function sessionProofNotDelivered(): ProofLost | null {
    const value = read(LOST);
    return value === undefined ? lostInMemory : value === TWO_FACTOR_ON || value === 'proofNotDelivered' ? value : null;
}

/** The proof this page holds now (read per request: a sign-in in another tab replaces it for every tab). */
export function storedSessionProof(): string | null {
    const value = read(KEY);
    return value === undefined ? memory : value && FORM.test(value) ? value : null;
}

// Some private modes read but do not write: find out before the first sign-in (store marks storage blocked).
store(KEY + '.check', '1');
store(KEY + '.check', null);

/** True when this browser does not let the page keep its proof: it lives in memory and ends with the tab. */
export const sessionProofKeptInMemory = (): boolean => blocked;

/** For the sign-in page: true the first time it asks while storage is blocked, false after that (said once). */
export function takeSessionProofStorageNotice(): boolean {
    const tell = blocked && !told;
    told ||= tell;
    return tell;
}

/** `send` with the proof added to this page's own /api/ requests. */
export function withSessionProof(send: typeof fetch): typeof fetch {
    // The proof does not get through, so the session this browser holds cannot be used from here: the page ends it at
    // once (the sign-out needs no proof) and the sign-in page says why, instead of signing in for ever. The two-factor
    // reason is not replaced by the plain one: the person still has to read that the change was applied.
    const lose = (lost: ProofLost) => {
        mark(sessionProofNotDelivered() === TWO_FACTOR_ON ? TWO_FACTOR_ON : lost);
        keep(null);
        // The sign-out's own outcome changes nothing here: one that cannot be sent does not fail this request, whose own
        // answer goes on (the session stays unusable from here all the same: no proof).
        return Promise.allSettled([send('/api/v1/auth/logout', { method: 'POST', headers: { [HEADER]: 'absent' } })]);
    };
    // A copy of an answer's body (a refusal's code, a sign-in's step), or null when it is not JSON: then it is none of
    // the answers looked for here, and the answer itself goes on to the page unchanged.
    const bodyOf = (answer: Response) => answer.clone().json().then(body => body, () => null);
    return async (input: RequestInfo | URL, init?: RequestInit) => {
        let address: URL;
        try {
            address = new URL(input instanceof Request ? input.url : String(input), location.href);
        } catch {
            return send(input, init);
        }
        const path = address.pathname;
        if (address.origin !== location.origin || !path.startsWith('/api/')) return send(input, init);
        const request = input instanceof Request ? input : null;
        const proofed = (proof: string | null): RequestInit => {
            const headers = new Headers(init?.headers ?? request?.headers);
            headers.set(HEADER, proof ?? 'absent');
            return { ...init, headers };
        };
        // A copy to send once more; none when the body cannot be sent twice.
        let spare: RequestInfo | URL | null = input;
        if (init?.body instanceof ReadableStream || request && (request.body || init?.body)) spare = null;
        else if (request) spare = request.clone();
        let used = storedSessionProof();
        const sent = used;
        let response = await send(input, proofed(sent));
        const take = (answer: Response) => {
            const proof = answer.headers.get(HEADER);
            // An answer that ended at another origin (a redirect) never hands this page a proof.
            if (proof && FORM.test(proof) && (!answer.url || new URL(answer.url).origin === location.origin)) keep(proof);
        };
        take(response);
        // An answer that gave a session and no proof: something on the way removed the header from it. A sign-in's own
        // answer is returned as it is (its first read then lands on the sign-in page with no error line); any other is
        // refused.
        if (SESSION.test(path) && response.ok && !FORM.test(response.headers.get(HEADER) ?? '')) {
            // A sign-in's first step that asks for the code gives no session; a body that cannot be read is none either.
            const login = path.includes('/login');
            const body = login && await bodyOf(response);
            if (!login || body && body.totp_required !== true) {
                await lose(path.endsWith('/enable') ? TWO_FACTOR_ON : 'proofNotDelivered');
                if (!login) return new Response(null, { status: 401 });
            }
        }
        // Not when no proof is held any more (this page ended its session): "absent" would only be refused.
        const now = storedSessionProof();
        if (spare && now && now !== sent && response.status === 401 && !init?.signal?.aborted && REFUSALS.test((await bodyOf(response))?.code)) {
            used = now;
            response = await send(spare, proofed(now));
            take(response);
        }
        // A stored proof of the proof's form answered "missing": the header did not arrive (a wrong value is a
        // mismatch), so something on the way removes it from this page's requests even though answers carry it. Once
        // per proof: requests that left with it at the same time find none stored any more. "From before the update" is
        // not read that way: the panel also gives it once the proof was accepted (the cookie-names transition), and
        // earlier releases give it for a wrong value.
        if (used && response.status === 401 && (await bodyOf(response))?.code === 'SIGNIN_PROOF_MISSING' && used === storedSessionProof()) await lose('proofNotDelivered');
        else if (used && response.ok && CHECK.test(path)) mark(null);
        // This page's own sign-out: the proof goes with the session.
        if (path === '/api/v1/auth/logout' && (init?.method ?? request?.method)?.toUpperCase() === 'POST') keep(null);
        return response;
    };
}

/** Wraps `window.fetch` once (main.tsx imports this module first). */
export function installSessionProof(target: { fetch: typeof fetch } = window): void {
    const current = target.fetch as typeof fetch & { sessionProof?: true };
    if (current.sessionProof) return;
    const wrapped = withSessionProof(current.bind(target)) as typeof fetch & { sessionProof?: true };
    wrapped.sessionProof = true;
    target.fetch = wrapped;
}

installSessionProof();
