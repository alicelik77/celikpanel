// The database tool's Open, page side (database tool join, slice S3; design C.3 with the planner's decision 5; the
// panel side is cmd/panel/dbmanager_target.go and the opening page of the API file, section 1).
//
// One Open, in this order:
// 1. in the click, a new window is opened on the panel's own opening page and its way back to this page is cut;
// 2. once THAT page has loaded (never the window's first, empty document), "Opening the database tool…" is written
//    into its element with DOM calls;
// 3. the pass is asked for, with the panel's interface language and its look (dbmShownLook); then "Signing in as {user}…";
// 4. the pass's address is checked (https, this host name, port 1925, the door's enter path, nothing else), and a
//    form with the one hidden field is built and submitted in the NEW window's own document. The pass is never put
//    into an address, a log, storage or this page's DOM;
// 5. a refusal closes the window; the card shows its state;
// 6. a window the browser did not open, or a form the page policy refused, gives the pass to the fallback: one button
//    whose own click submits a POST form with target _blank (submitDbmFallback); after the pass's life the button
//    gives way to the ordinary Open again. This is the one place the pass touches this page's DOM: a browser submits
//    only a form that is in a document, so the form is added for the instant of its submit and removed at once.
// Every wait is bounded, and every end is a state the person can act on.
//
// Veritabanı aracını açma, sayfa tarafı: pencere tıklamada panelin açılış sayfasında açılır ve geri yolu kesilir;
// sayfa yüklenince cümleler yazılır, geçiş istenir, adres denetlenir ve form yeni pencerenin kendi belgesinde
// gönderilir. Geçiş hiçbir adrese ya da kayda girmez; bu sayfanın belgesine yalnız yedek düğmenin formuyla, gönderim
// anı kadar girer. Her bekleme sınırlıdır.

import { decodeDbmState, dbmPassURL, type DbmState } from './dbManagerState';

export const DBM_DOOR_PORT = '1925';
export const DBM_ENTER_PATH = '/.celikpanel/enter';
export const DBM_OPENING_PATH = '/api/v1/dbmanager/opening';
export const DBM_OPENING_ELEMENT = 'dbm-opening';
/** The form field that carries the pass. */
export const DBM_PASS_FIELD = 't';

/** The parts of an element, a document and a window this module uses. */
export interface DbmElement {
    textContent: string | null;
    appendChild(child: DbmElement): unknown;
    setAttribute(name: string, value: string): void;
    remove?(): void;
    submit?(): void;
    method?: string;
    action?: string;
    target?: string;
    type?: string;
    name?: string;
    value?: string;
}

type ViolationListener = (event: { blockedURI?: string; violatedDirective?: string; effectiveDirective?: string }) => void;

export interface DbmDocument {
    readyState: string;
    URL: string;
    body: DbmElement | null;
    documentElement?: { lang: string } | null;
    getElementById(id: string): DbmElement | null;
    createElement(tag: string): DbmElement;
    addEventListener(type: 'securitypolicyviolation', listener: ViolationListener): void;
    removeEventListener(type: 'securitypolicyviolation', listener: ViolationListener): void;
}

export interface DbmWindow {
    opener: unknown;
    closed: boolean;
    close(): void;
    /** Readable while the window shows a page of the panel's own origin. */
    readonly document: DbmDocument;
}

export type DbmLanguage = 'en' | 'tr';

/** How the panel looks to the person now: what the tool's window is opened in. A part that is not known is left out. */
export interface DbmLook {
    look?: 'light' | 'dark';
    style?: string;
}

/**
 * The look on the page at this moment, read where theme/ThemeProvider.tsx puts it: the class `dark` on <html> (a
 * choice that follows the device is resolved there already) and the style in data-theme, absent for the default one.
 */
export function dbmShownLook(root: { classList?: { contains(name: string): boolean }; dataset?: { theme?: string } } | null | undefined): DbmLook {
    return {
        ...(root?.classList ? { look: root.classList.contains('dark') ? 'dark' as const : 'light' as const } : {}),
        ...(root?.dataset ? { style: root.dataset.theme || 'celik' } : {}),
    };
}

export interface DbmOpenTarget {
    domainId: number;
    databaseId: number;
    user: string;
}

export interface DbmOpenDeps {
    open: (url: string, target: string) => DbmWindow | null;
    send: (url: string, init: RequestInit) => Promise<Response>;
    /** The panel page's own host name (location.hostname). */
    hostname: string;
    /** The panel's interface language: the tool's page opens in it. */
    language: DbmLanguage;
    /** The panel's look at the click (dbmShownLook); the panel takes only the words it knows. */
    look?: DbmLook;
    /** The two sentences, already in the interface language. */
    sentences: { opening: string; signingIn: string };
    /** Told each time a sentence is written, so the card says the same. */
    onSentence?: (step: 'opening' | 'signing_in') => void;
    wait?: (ms: number) => Promise<void>;
    now?: () => number;
    /** How long the opening page may take to load. */
    pageLoadMs?: number;
    /** How long the pass may take to arrive. */
    passMs?: number;
    /** How long a refused form is watched for after it was submitted. */
    policyWatchMs?: number;
    pollMs?: number;
}

/** A pass held in memory only, for the fallback button. */
export interface DbmHeldPass {
    action: string;
    pass: string;
    /** When the button gives way to the ordinary Open again (ten seconds before the pass's own end). */
    giveWayAt: number;
}

export type DbmOpenOutcome =
    /** The form was submitted in the new window; the window is watched until it is gone. */
    | { kind: 'opened'; window: DbmWindow }
    /** No window, or the window's form was refused by the page policy: the fallback button with this pass. */
    | { kind: 'fallback'; why: 'blocked' | 'policy'; held: DbmHeldPass }
    /** The panel refused; `state` when the refusal carries one (API file 0.2). */
    | { kind: 'refused'; status: number; code: string; state: DbmState | null }
    /** The new window did not show the panel's opening page in time, or showed something else. */
    | { kind: 'page_failed' }
    /** The person closed the new window before the pass was asked: nothing was asked. */
    | { kind: 'closed' }
    /** No answer, or an answer that could not be read: nothing was opened. */
    | { kind: 'unanswered' }
    /** The answer named an address that is not the door's: nothing was submitted. */
    | { kind: 'bad_answer' };

const defaultWait = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

// The pass's address when it is exactly the door's enter address on this host name, otherwise null.
export function dbmDoorAction(raw: unknown, hostname: string): string | null {
    if (typeof raw !== 'string') return null;
    let address: URL;
    try {
        address = new URL(raw);
    } catch {
        return null;
    }
    if (address.protocol !== 'https:' || address.hostname !== hostname || address.port !== DBM_DOOR_PORT
        || address.pathname !== DBM_ENTER_PATH || address.username || address.password || address.search || address.hash) return null;
    return address.href;
}

function pathOf(url: string): string {
    try {
        return new URL(url).pathname;
    } catch {
        return '';
    }
}

const closeQuietly = (win: DbmWindow | null) => {
    try { win?.close(); } catch { /* already closed */ }
};

const isClosed = (win: DbmWindow) => {
    try {
        return win.closed === true;
    } catch {
        return false;
    }
};

// Waits, bounded, until the window shows the panel's opening page and has finished loading it. The window's first
// document (about:blank) is never written into. Answers the document, 'closed' when the person closed the window,
// or null when the page did not come (or is not the panel's opening page).
async function openingPage(win: DbmWindow, deps: DbmOpenDeps): Promise<DbmDocument | 'closed' | null> {
    const wait = deps.wait ?? defaultWait;
    const now = deps.now ?? Date.now;
    const until = now() + (deps.pageLoadMs ?? 15_000);
    for (;;) {
        if (isClosed(win)) return 'closed';
        let doc: DbmDocument | null = null;
        try {
            doc = win.document;
        } catch {
            doc = null;
        }
        if (doc && doc.readyState === 'complete' && pathOf(doc.URL) === DBM_OPENING_PATH) {
            return doc.getElementById(DBM_OPENING_ELEMENT) ? doc : null;
        }
        if (now() >= until) return null;
        await wait(deps.pollMs ?? 100);
    }
}

function say(doc: DbmDocument, sentence: string, language: DbmLanguage) {
    const element = doc.getElementById(DBM_OPENING_ELEMENT);
    if (!element) return;
    try {
        if (doc.documentElement) doc.documentElement.lang = language;
    } catch { /* the sentence still goes in */ }
    element.textContent = sentence;
}

type PassAnswer = { kind: 'pass'; held: DbmHeldPass } | Extract<DbmOpenOutcome, { kind: 'refused' | 'unanswered' | 'bad_answer' }>;

// Asks the panel for one pass, bounded. A pass that arrives after the bound is not used.
async function askPass(target: DbmOpenTarget, deps: DbmOpenDeps): Promise<PassAnswer> {
    const wait = deps.wait ?? defaultWait;
    const now = deps.now ?? Date.now;
    const controller = typeof AbortController === 'undefined' ? null : new AbortController();
    const asked = (async (): Promise<PassAnswer> => {
        let response: Response;
        try {
            response = await deps.send(dbmPassURL(target.domainId, target.databaseId), {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ language: deps.language, ...deps.look }),
                cache: 'no-store',
                credentials: 'same-origin',
                ...(controller ? { signal: controller.signal } : {}),
            });
        } catch {
            return { kind: 'unanswered' };
        }
        let body: unknown = null;
        try {
            body = await response.json();
        } catch {
            body = null;
        }
        const fields = (body && typeof body === 'object' ? body : {}) as Record<string, unknown>;
        if (!response.ok) {
            return {
                kind: 'refused',
                status: response.status,
                code: typeof fields.code === 'string' ? fields.code : '',
                state: decodeDbmState(fields.state),
            };
        }
        if (body === null) return { kind: 'unanswered' };
        const action = dbmDoorAction(fields.action, deps.hostname);
        const pass = typeof fields.pass === 'string' && fields.pass !== '' ? fields.pass : null;
        if (!action || !pass) return { kind: 'bad_answer' };
        const life = typeof fields.expires_in === 'number' && fields.expires_in > 0 ? Math.min(fields.expires_in, 60) : 60;
        return { kind: 'pass', held: { action, pass, giveWayAt: now() + Math.max(life - 10, 1) * 1000 } };
    })();
    const bound = wait(deps.passMs ?? 30_000).then((): PassAnswer => {
        controller?.abort();
        return { kind: 'unanswered' };
    });
    return Promise.race([asked, bound]);
}

// Builds the form in `doc` with the one hidden field and submits it there. The form is removed again at once when
// it stays in this document (the fallback on the panel page).
function submitIn(doc: DbmDocument, held: DbmHeldPass, target: string | null) {
    const form = doc.createElement('form');
    form.method = 'post';
    form.action = held.action;
    if (target) {
        form.target = target;
        form.setAttribute('rel', 'noopener noreferrer');
    }
    const field = doc.createElement('input');
    field.type = 'hidden';
    field.name = DBM_PASS_FIELD;
    field.value = held.pass;
    form.appendChild(field);
    const parent = doc.body;
    if (!parent || typeof form.submit !== 'function') throw new Error('no form');
    parent.appendChild(form);
    try {
        form.submit();
    } finally {
        if (target) {
            try { form.remove?.(); } catch { /* the form goes with the page */ }
        }
    }
}

// Watches `doc` for the page policy refusing a form or a request to the door (port 1925), for at most `ms`.
export async function watchDbmPolicy(doc: DbmDocument, run: () => void, deps: Pick<DbmOpenDeps, 'wait' | 'now' | 'pollMs'>, ms: number): Promise<boolean> {
    const wait = deps.wait ?? defaultWait;
    const now = deps.now ?? Date.now;
    let refused = false;
    const listener: ViolationListener = (event) => {
        const directive = event.effectiveDirective || event.violatedDirective || '';
        if (directive.startsWith('form-action') || (event.blockedURI ?? '').includes(`:${DBM_DOOR_PORT}`)) refused = true;
    };
    doc.addEventListener('securitypolicyviolation', listener);
    try {
        try {
            run();
        } catch {
            refused = true;
        }
        const until = now() + ms;
        while (!refused && now() < until) await wait(deps.pollMs ?? 100);
    } finally {
        try { doc.removeEventListener('securitypolicyviolation', listener); } catch { /* the document is gone */ }
    }
    return refused;
}

/**
 * Opens the database tool for one database. The window is opened synchronously, before the first await, so the
 * browser counts it as the click's own; its opener is cut at once.
 */
export async function openDbManager(target: DbmOpenTarget, deps: DbmOpenDeps): Promise<DbmOpenOutcome> {
    let win: DbmWindow | null = null;
    try {
        win = deps.open(DBM_OPENING_PATH, '_blank');
    } catch {
        win = null;
    }
    if (win) {
        try {
            win.opener = null;
        } catch {
            // A window whose way back cannot be cut is not used.
            closeQuietly(win);
            win = null;
        }
    }
    if (!win) {
        const answer = await askPass(target, deps);
        return answer.kind === 'pass' ? { kind: 'fallback', why: 'blocked', held: answer.held } : answer;
    }
    const doc = await openingPage(win, deps);
    if (doc === 'closed') return { kind: 'closed' };
    if (!doc) {
        closeQuietly(win);
        return { kind: 'page_failed' };
    }
    say(doc, deps.sentences.opening, deps.language);
    deps.onSentence?.('opening');
    const answer = await askPass(target, deps);
    if (answer.kind !== 'pass') {
        closeQuietly(win);
        return answer;
    }
    // Closed by the person while the pass was asked: the pass is left to end unused.
    if (isClosed(win)) return { kind: 'closed' };
    say(doc, deps.sentences.signingIn, deps.language);
    deps.onSentence?.('signing_in');
    const held = answer.held;
    const refused = await watchDbmPolicy(doc, () => submitIn(doc, held, null), deps, deps.policyWatchMs ?? 1_500);
    if (refused) {
        closeQuietly(win);
        return { kind: 'fallback', why: 'policy', held };
    }
    return { kind: 'opened', window: win };
}

/**
 * The fallback button's own click: a POST form with target _blank, built on the panel page, submitted and removed
 * at once. Answers whether this page's policy refused it (the page was loaded with a policy that does not name the
 * door; a reload of the page is then the way).
 */
export async function submitDbmFallback(doc: DbmDocument, held: DbmHeldPass, deps: Pick<DbmOpenDeps, 'wait' | 'now' | 'pollMs'> = {}, watchMs = 1_500): Promise<'sent' | 'refused'> {
    const refused = await watchDbmPolicy(doc, () => submitIn(doc, held, '_blank'), deps, watchMs);
    return refused ? 'refused' : 'sent';
}

/** How long the card keeps "Signing in as {user}…" while it watches the window, before it reads the state again. */
export const DBM_WINDOW_WATCH_MS = 30_000;

// Waits, bounded, until the window is gone (the door's answer moves it out of this page's reach, or the person
// closed it). Reads only.
export async function watchDbmWindow(win: DbmWindow, deps: Pick<DbmOpenDeps, 'wait' | 'now'> = {}, ms = DBM_WINDOW_WATCH_MS, every = 500): Promise<void> {
    const wait = deps.wait ?? defaultWait;
    const now = deps.now ?? Date.now;
    const until = now() + ms;
    while (!isClosed(win) && now() < until) await wait(every);
}
