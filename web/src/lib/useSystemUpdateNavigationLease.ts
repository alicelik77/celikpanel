import { useCallback, useEffect, useLayoutEffect, useReducer, useRef } from 'react';
import {
    SYSTEM_UPDATE_NAVIGATION_RELEASE_KEY,
    rememberSystemUpdateNavigationActive,
    rememberSystemUpdateNavigationRelease,
    systemUpdateNavigationBlocked,
    systemUpdateNavigationReleasedInStorage,
    systemUpdateNavigationSpan,
    type SystemUpdateNavigationActivity,
    type SystemUpdateNavigationReleaseStorage,
} from './systemUpdateWatchdog';

type TimerHandle = ReturnType<typeof setTimeout>;

export type SystemUpdateNavigationLeaseRuntime = {
    now?: () => number;
    monotonicNow?: () => number;
    schedule?: (callback: () => void, delay: number) => TimerHandle;
    cancel?: (timer: TimerHandle) => void;
    storage?: SystemUpdateNavigationReleaseStorage | null;
    subscribe?: (released: (identity: string) => void) => () => void;
    subscribeWake?: (wake: () => void) => () => void;
};

export type SystemUpdateNavigationLease = {
    blocked: boolean;
    released: boolean;
    release: () => void;
};

const defaultNow = () => Date.now();
const defaultMonotonicNow = () => typeof performance === 'undefined' ? Date.now() : performance.now();
const defaultSchedule = (callback: () => void, delay: number) => setTimeout(callback, delay);
const defaultCancel = (timer: TimerHandle) => clearTimeout(timer);

function defaultStorage(): SystemUpdateNavigationReleaseStorage | null {
    try {
        return typeof window === 'undefined' ? null : window.localStorage;
    } catch {
        return null;
    }
}

function defaultSubscribe(released: (identity: string) => void): () => void {
    const storage = defaultStorage();
    if (typeof window === 'undefined' || !storage) return () => {};
    const onStorage = (event: StorageEvent) => {
        if (event.storageArea !== storage
            || event.key !== SYSTEM_UPDATE_NAVIGATION_RELEASE_KEY
            || typeof event.newValue !== 'string') return;
        released(event.newValue);
    };
    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
}

function defaultSubscribeWake(wake: () => void): () => void {
    if (typeof window === 'undefined' || typeof document === 'undefined') return () => {};
    const onVisibility = () => {
        if (document.visibilityState === 'visible') wake();
    };
    window.addEventListener('focus', wake);
    window.addEventListener('pageshow', wake);
    document.addEventListener('visibilitychange', onVisibility);
    return () => {
        window.removeEventListener('focus', wake);
        window.removeEventListener('pageshow', wake);
        document.removeEventListener('visibilitychange', onVisibility);
    };
}

function initiallyBlocked(
    identity: string | null,
    createdAt: number | null,
    now: number,
    storage: SystemUpdateNavigationReleaseStorage | null,
    activity: SystemUpdateNavigationActivity,
): boolean {
    if (!identity || createdAt === null) return false;
    if (systemUpdateNavigationReleasedInStorage(storage, identity)) return false;
    // Past the two minutes only a page that has read nothing yet begins locked,
    // for an update this browser remembers as active (a reload in its middle).
    return systemUpdateNavigationBlocked(createdAt, now, activity === 'unread'
        ? systemUpdateNavigationSpan(activity, storage, identity) : undefined);
}

// The lease is intentionally monotonic for an exact operation identity. Once
// released, no phase transition, authentication event, wall-clock correction,
// reload, or sibling-tab event may reacquire the global navigation lock.
//
// The lock lasts two minutes from the update's start, or, while the update is
// known to be active, until that ends, at most six minutes (activity,
// systemUpdateNavigationSpan). An update the server never answered for keeps
// the two minutes. Nothing re-opens a released lock.
export function useSystemUpdateNavigationLease(
    identity: string | null,
    createdAt: number | null,
    requested: boolean,
    activity: SystemUpdateNavigationActivity,
    runtime: SystemUpdateNavigationLeaseRuntime = {},
): SystemUpdateNavigationLease {
    const now = runtime.now ?? defaultNow;
    const monotonicNow = runtime.monotonicNow ?? defaultMonotonicNow;
    const schedule = runtime.schedule ?? defaultSchedule;
    const cancel = runtime.cancel ?? defaultCancel;
    const storage = runtime.storage === undefined ? defaultStorage() : runtime.storage;
    const subscribe = runtime.subscribe ?? defaultSubscribe;
    const subscribeWake = runtime.subscribeWake ?? defaultSubscribeWake;
    const [, render] = useReducer((value: number) => value + 1, 0);
    // anchor: the monotonic moment that corresponds to createdAt, fixed once
    // per identity, so a deadline that moves with what is known of the update is
    // measured on the same monotonic scale and a wall-clock rollback between two
    // runs of the timer effect cannot lengthen the lock.
    const stateRef = useRef<{ identity: string | null; blocked: boolean; engaged: boolean; anchor: number | null } | null>(null);

    if (stateRef.current === null || stateRef.current.identity !== identity) {
        stateRef.current = {
            identity,
            blocked: initiallyBlocked(identity, createdAt, now(), storage, activity),
            engaged: false,
            anchor: null,
        };
    }
    if (requested && stateRef.current.blocked) stateRef.current.engaged = true;

    const release = useCallback((releasedIdentity: string, persist: boolean) => {
        const state = stateRef.current;
        if (!state?.blocked || state.identity !== releasedIdentity) return;
        state.blocked = false;
        if (persist) rememberSystemUpdateNavigationRelease(storage, releasedIdentity);
        render();
    }, [storage]);

    const blocked = stateRef.current.blocked;

    // If a lock that was actually shown becomes inapplicable (authentication
    // pause, terminal transition, or exact-record reconciliation), release it
    // permanently before the next paint. Resuming the same identity can never
    // re-open the full-page modal.
    useLayoutEffect(() => {
        if (identity && blocked && stateRef.current?.engaged && !requested) release(identity, true);
    }, [blocked, identity, release, requested]);

    useEffect(() => {
        if (!identity || createdAt === null || !blocked) return undefined;
        const elapsed = now() - createdAt;
        const state = stateRef.current;
        if (state && state.identity === identity && state.anchor === null) state.anchor = monotonicNow() - elapsed;
        const anchor = state?.anchor ?? Number.NaN;
        // A hidden tab runs its timers late, so the time is always read again;
        // what another tab learned about this update is read with it. setTimeout
        // is monotonic within the live document, and a wall-clock rollback cannot
        // extend the lock.
        let timer: TimerHandle | null = null;
        const checkDeadline = () => {
            const span = systemUpdateNavigationSpan(activity, storage, identity);
            const wallElapsed = now() - createdAt;
            const monotonicElapsed = monotonicNow() - anchor;
            const passed = Number.isFinite(monotonicElapsed) ? Math.max(wallElapsed, monotonicElapsed) : wallElapsed;
            if (timer !== null) cancel(timer);
            timer = null;
            if (!Number.isFinite(wallElapsed) || wallElapsed < 0 || passed >= span) release(identity, true);
            else timer = schedule(checkDeadline, span - passed);
        };
        checkDeadline();
        if (timer === null) return undefined;
        const unsubscribe = subscribe((releasedIdentity) => {
            if (releasedIdentity === identity) release(identity, false);
        });
        const unsubscribeWake = subscribeWake(checkDeadline);
        return () => {
            if (timer !== null) cancel(timer);
            unsubscribe();
            unsubscribeWake();
        };
    }, [activity, blocked, cancel, createdAt, identity, monotonicNow, now, release, schedule, storage, subscribe, subscribeWake]);

    useEffect(() => {
        if (identity && blocked && activity === 'known') rememberSystemUpdateNavigationActive(storage, identity);
    }, [activity, blocked, identity, storage]);

    useEffect(() => {
        if (identity && !blocked) rememberSystemUpdateNavigationRelease(storage, identity);
    }, [blocked, identity, storage]);

    const releaseLease = useCallback(() => {
        if (identity) release(identity, true);
    }, [identity, release]);

    return { blocked, released: !blocked, release: releaseLease };
}
