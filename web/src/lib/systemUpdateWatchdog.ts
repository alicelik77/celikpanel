// A signed self-update worker has its own durable systemd lifecycle. The
// browser must not hold the whole application hostage while that independent
// recovery path is proving a result. This deadline releases navigation only;
// the canonical update marker remains authoritative and continues to disable
// every competing update action.
export const SYSTEM_UPDATE_BLOCKING_DEADLINE_MS = 2 * 60_000;

// While the server's last word is that this update is active, the lock stays
// until the update has ended, at most this long from its start (owner report of
// 24 Dec 2026: the window was gone at T+2:36 with the panel still restarting).
// Before, only a lost read seen inside the two minutes made the lock longer, and
// the next answered read ended it. So the lock went in the middle of an update
// whose restart began after two minutes, whose first lost read came later than
// that (reads are up to 15 s apart, and a minute or more in a hidden tab), or
// whose panel answered once between two restarts. The bound is the update's
// restart window, SYSTEM_UPDATE_EXPECTED_RESTART_MS (a test keeps them equal);
// this module imports nothing so that it stays usable on its own.
//
// Sunucunun son sozu guncellemenin surdugu ise kilit, guncelleme bitene kadar
// kalir; ust sinir baslangictan 6 dakikadir.
export const SYSTEM_UPDATE_RESTART_NAVIGATION_LIMIT_MS = 6 * 60_000;

// What this document knows about the update that holds the lock:
// - known: the server said it is active, and nothing has ended it since. A read
//   that was lost or established nothing does not change that.
// - unread: the server has not answered for it in this document yet (a page
//   that was reloaded, another tab). What this browser remembers counts.
// - none: it ended, the server does not know it, or it has not been sent yet.
export type SystemUpdateNavigationActivity = 'known' | 'unread' | 'none';

// The exact update the server said is active, for a page that is reloaded in
// the middle of it and for this browser's other tabs.
export const SYSTEM_UPDATE_NAVIGATION_ACTIVE_KEY = 'celikpanel.system-update-navigation-active.v1';

// How long after its start the lock of this update may last.
export function systemUpdateNavigationSpan(
    activity: SystemUpdateNavigationActivity,
    storage: SystemUpdateNavigationReleaseStorage | null,
    identity: string,
): number {
    return activity === 'known' || (activity === 'unread' && storedIdentity(storage, SYSTEM_UPDATE_NAVIGATION_ACTIVE_KEY) === identity)
        ? SYSTEM_UPDATE_RESTART_NAVIGATION_LIMIT_MS : SYSTEM_UPDATE_BLOCKING_DEADLINE_MS;
}

export const SYSTEM_UPDATE_NAVIGATION_RELEASE_KEY = 'celikpanel.system-update-navigation-release.v1';

export type SystemUpdateNavigationReleaseStorage = Pick<Storage, 'getItem' | 'setItem'>;

type SystemUpdatePageLockApplication = Pick<HTMLElement, 'inert' | 'setAttribute' | 'removeAttribute'>;
type SystemUpdatePageLockWindow = {
    addEventListener: (type: 'beforeunload', listener: (event: BeforeUnloadEvent) => void) => void;
    removeEventListener: (type: 'beforeunload', listener: (event: BeforeUnloadEvent) => void) => void;
};
type SystemUpdatePageLockDocument = { body: { style: { overflow: string } } };

export function acquireSystemUpdatePageLock(
    application: SystemUpdatePageLockApplication | null,
    programmaticReload: () => boolean,
    targetWindow: SystemUpdatePageLockWindow = window,
    targetDocument: SystemUpdatePageLockDocument = document,
): () => void {
    const previousOverflow = targetDocument.body.style.overflow;
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
        if (programmaticReload()) return;
        event.preventDefault();
        event.returnValue = '';
    };
    if (application) {
        application.inert = true;
        application.setAttribute('aria-busy', 'true');
    }
    targetDocument.body.style.overflow = 'hidden';
    targetWindow.addEventListener('beforeunload', onBeforeUnload);
    return () => {
        targetWindow.removeEventListener('beforeunload', onBeforeUnload);
        if (application) {
            application.inert = false;
            application.removeAttribute('aria-busy');
        }
        targetDocument.body.style.overflow = previousOverflow;
    };
}

export function systemUpdateNavigationBlocked(
    createdAt: number,
    now: number,
    span = SYSTEM_UPDATE_BLOCKING_DEADLINE_MS,
): boolean {
    // An invalid or future wall-clock value must never create an unbounded
    // navigation lock. Returning background is fail-safe because callers keep
    // the exact operation marker and mutation gate intact.
    return Number.isFinite(createdAt) && createdAt > 0
        && Number.isFinite(now) && now >= createdAt
        && now - createdAt < span;
}

export function systemUpdateGlobalNavigationBlocked(
    operationBlocks: boolean,
    navigationLeaseBlocked: boolean,
): boolean {
    // Canonical uncertainty is deliberately absent here. Callers keep update
    // mutations fail-closed through their independent `occupied` gate, while
    // this short-lived lease controls only whole-application navigation.
    return operationBlocks && navigationLeaseBlocked;
}

export function systemUpdateMutationLocked(
    canonicalReady: boolean,
    operationPresent: boolean,
): boolean {
    // Navigation is a bounded convenience lease; mutation authority is not.
    // Unknown canonical state and every exact in-flight/terminal record remain
    // fail-closed until the canonical record is proven and acknowledged.
    return !canonicalReady || operationPresent;
}

export function systemUpdateExactTrackingAllowed(
    operationPresent: boolean,
    canonicalReady: boolean,
    navigationReleased: boolean,
): boolean {
    return operationPresent && (canonicalReady || navigationReleased);
}

export function systemUpdateExactStatusPath(requestID: string): string {
    return `/api/v1/panel/update/status?request_id=${encodeURIComponent(requestID)}`;
}

function storedIdentity(storage: SystemUpdateNavigationReleaseStorage | null, key: string): string | null {
    try {
        return storage?.getItem(key) ?? null;
    } catch {
        return null;
    }
}

export function systemUpdateNavigationReleasedInStorage(
    storage: SystemUpdateNavigationReleaseStorage | null,
    identity: string,
): boolean {
    return Boolean(identity) && storedIdentity(storage, SYSTEM_UPDATE_NAVIGATION_RELEASE_KEY) === identity;
}

function storeIdentity(storage: SystemUpdateNavigationReleaseStorage | null, key: string, identity: string): void {
    if (!storage || !identity) return;
    try {
        storage.setItem(key, identity);
    } catch {
        // The navigation lock is a bounded browser-side convenience. A storage
        // failure must never change the canonical mutation lock.
    }
}

export function rememberSystemUpdateNavigationRelease(
    storage: SystemUpdateNavigationReleaseStorage | null,
    identity: string,
): void {
    storeIdentity(storage, SYSTEM_UPDATE_NAVIGATION_RELEASE_KEY, identity);
}

export function rememberSystemUpdateNavigationActive(
    storage: SystemUpdateNavigationReleaseStorage | null,
    identity: string,
): void {
    storeIdentity(storage, SYSTEM_UPDATE_NAVIGATION_ACTIVE_KEY, identity);
}
