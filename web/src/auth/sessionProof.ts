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
 * - such an answer that comes without its proof (something in front of the panel removed the header) gives a
 *   session this page cannot use: the page ends it and the sign-in page says why (sessionProofNotDelivered);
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
/** The refusals the panel makes for the proof itself, before any handler ran. */
const REFUSALS = ['SIGNIN_PROOF_MISMATCH', 'SIGNIN_PROOF_MISSING', 'SIGNIN_FROM_BEFORE_UPDATE'];

/** Set while a sign-in's answer came without its proof (something on the way removed the header). */
const LOST = KEY + '.not-delivered';
/** The answers that give this browser a new session: a sign-in, its second step, "Log in as", Return, the three
 * two-factor changes (cmd/panel issueSessionCookie). Pinned against the panel's own list by tests. */
const SESSION = /^\/api\/v1\/(auth\/(login(\/totp)?|unimpersonate|2fa\/(setup|enable|disable))|users\/\d+\/impersonate)$/;

let memory: string | null = null;
let lostInMemory = false;
let blocked = false;
let told = false;

// Writes the proof (null deletes it), or with `lost` the mark that the proof was not delivered. Only a stored proof
// clears that mark (a sign-out keeps it). Storage that cannot be written holds nothing for this tab from then on.
function keep(value: string | null, lost = false): void {
    memory = value;
    if (value || lost) lostInMemory = lost;
    if (!blocked) {
        try {
            if (value) localStorage.setItem(KEY, value);
            else localStorage.removeItem(KEY);
            if (lost) localStorage.setItem(LOST, '1');
            else if (value) localStorage.removeItem(LOST);
        } catch {
            blocked = true;
        }
    }
}

/**
 * True while the last answer that gave this browser a session came without its proof (a proxy or a security program
 * in front of the panel that drops unknown headers). The panel requires the proof (slice S2), so that session cannot
 * be used from here: the page ended it and the sign-in page says why on every load, instead of signing in for ever.
 * Cleared as soon as a proof is stored.
 */
export function sessionProofNotDelivered(): boolean {
    if (!blocked) {
        try {
            return localStorage.getItem(LOST) === '1';
        } catch {
            blocked = true;
        }
    }
    return lostInMemory;
}

/** The proof this page holds now (read per request: a sign-in in another tab replaces it for every tab). */
export function storedSessionProof(): string | null {
    if (!blocked) {
        try {
            const value = localStorage.getItem(KEY);
            return value && FORM.test(value) ? value : null;
        } catch {
            blocked = true;
        }
    }
    return memory;
}

// Some private modes read but do not write: find out before the first sign-in.
try {
    localStorage.setItem(KEY + '.check', '1');
    localStorage.removeItem(KEY + '.check');
} catch {
    blocked = true;
}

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
    return async (input: RequestInfo | URL, init?: RequestInit) => {
        let address: URL;
        try {
            address = new URL(input instanceof Request ? input.url : String(input), location.href);
        } catch {
            return send(input, init);
        }
        if (address.origin !== location.origin || !address.pathname.startsWith('/api/')) return send(input, init);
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
        const sent = storedSessionProof();
        let response = await send(input, proofed(sent));
        const take = (answer: Response) => {
            const proof = answer.headers.get(HEADER);
            // An answer that ended at another origin (a redirect) never hands this page a proof.
            if (proof && FORM.test(proof) && (!answer.url || new URL(answer.url).origin === location.origin)) keep(proof);
        };
        take(response);
        // An answer that gave a session and no proof: something on the way removed the header. The panel refuses every
        // request of that session from this browser, so the page ends it at once (the sign-out needs no proof) and the
        // sign-in page says why (sessionProofNotDelivered), instead of signing in for ever. A sign-in's own answer is
        // returned as it is (its first read then lands on the sign-in page with no error line); any other is refused.
        if (SESSION.test(address.pathname) && response.ok && !FORM.test(response.headers.get(HEADER) ?? '')) {
            // A sign-in's first step that asks for the code gives no session; a body that cannot be read is none either.
            const login = address.pathname.includes('/login');
            if (!login || await response.clone().json().then(body => !!body && body.totp_required !== true, () => false)) {
                keep(null, true);
                // A sign-out that cannot be sent fails this request too: the session stays unusable from here (no proof).
                await send('/api/v1/auth/logout', { method: 'POST', headers: { [HEADER]: 'absent' } });
                if (!login) return new Response(null, { status: 401 });
            }
        }
        const now = storedSessionProof();
        if (spare && now !== sent && response.status === 401 && !init?.signal?.aborted) {
            const code = await response.clone().json().then(body => body?.code, () => null);
            if (REFUSALS.includes(code)) {
                response = await send(spare, proofed(now));
                take(response);
            }
        }
        // This page's own sign-out: the proof goes with the session.
        if (address.pathname === '/api/v1/auth/logout' && (init?.method ?? request?.method)?.toUpperCase() === 'POST') keep(null);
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
