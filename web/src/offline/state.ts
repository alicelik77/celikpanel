// The three states of the recovery page kept in the browser, one at a time
// (alpha.166, 12 December 2026). An owner met the page after an update that
// had already finished: it said the connection was unavailable, gave SSH
// commands, and stayed so until he pressed "Open panel" although the panel was
// answering. Now:
//   waiting      the first two minutes: a wait that moves, no command, no
//                button; the page asks every 3 seconds;
//   unavailable  no answer after two minutes: the help, the saved operation
//                reference and the owner's read-only SSH commands; every
//                15 seconds;
//   answering    the panel answers but the automatic return is used up (or
//                cannot be counted): one sentence and "Open panel".
// In every state an answer takes the page back to the panel by itself while
// the return is allowed, also in a tab that is not shown. When the tab is shown
// again (or the browser shows the kept page again) the wait starts again and
// the page asks at once, so a person who comes back sees the wait first. The
// page proves only that the panel answers (D-025).
//
// Tarayicida kayitli kurtarma sayfasinin uc durumu: ilk iki dakika bekleme
// (komut ve dugme yok, 3 saniyede bir sorar); iki dakikadan sonra yanit yoksa
// yardim ve SSH komutlari (15 saniyede bir); panel yanit verir ama kendiliginden
// donus hakki bittiyse tek cumle ve "Paneli ac". Yanit gelince sayfa panele
// kendiliginden doner.

export type OfflineState = 'waiting' | 'unavailable' | 'answering';

/** How long the page shows the wait before it shows the help. */
export const WAIT_MS = 120_000;
/** How often the page asks while it shows the wait, and afterwards. */
export const WAITING_CHECK_MS = 3000;
export const LATER_CHECK_MS = 15_000;

/** The automatic return: at most RETURN_LIMIT within RETURN_WINDOW_MS, per tab. */
export const RETURN_KEY = 'celikpanel.offline-returns';
export const RETURN_LIMIT = 2;
export const RETURN_WINDOW_MS = 120_000;

/** How long after its start this browser's update record may name the restart (as UPDATE_CAUSE_WINDOW_MS). */
export const RESTART_NAMED_MS = 30 * 60 * 1000;

/**
 * Whether the wait may say "The panel is restarting": this browser's own update
 * record carries the update's start (`created_at`, in the record's marker or in
 * the earlier bare marker) and that start is less than RESTART_NAMED_MS ago and
 * not in the future. Anything else, an unreadable record included, gives the
 * neutral wait. It never asserts the update's outcome.
 */
export function restartNamed(raw: string | null, now: number): boolean {
    if (!raw || raw.length > 8192) return false;
    try {
        const value = JSON.parse(raw);
        const marker = value?.state_version === 1 ? value.marker : value;
        const started = marker?.marker_version === 1 ? marker.created_at : undefined;
        if (typeof started !== 'number' || !Number.isFinite(started) || started <= 0) return false;
        return started <= now && now - started < RESTART_NAMED_MS;
    } catch {
        return false;
    }
}

/** The state the page shows: shownFor is how long it has been on screen. */
export function offlineState(shownFor: number, answeredWithoutReturn: boolean): OfflineState {
    if (answeredWithoutReturn) return 'answering';
    return shownFor < WAIT_MS ? 'waiting' : 'unavailable';
}

export function checkDelay(state: OfflineState): number {
    return state === 'waiting' ? WAITING_CHECK_MS : LATER_CHECK_MS;
}

type TabStorage = Pick<Storage, 'getItem' | 'setItem'>;

/**
 * Counts one automatic return in this tab and says whether it may be made.
 * The kept value is read back only as numbers: times within the window count,
 * anything else is dropped. Storage that cannot be read or written refuses the
 * return, because a return that cannot be counted could repeat without end.
 */
export function takeAutomaticReturn(storage: () => TabStorage, now: number): boolean {
    try {
        const tab = storage();
        const raw = tab.getItem(RETURN_KEY) ?? '';
        const kept = (raw.length > 256 ? '' : raw).split(',').map(Number)
            .filter(at => Number.isFinite(at) && at <= now && now - at < RETURN_WINDOW_MS);
        if (kept.length >= RETURN_LIMIT) return false;
        const next = [...kept, now].join(',');
        tab.setItem(RETURN_KEY, next);
        return tab.getItem(RETURN_KEY) === next;
    } catch {
        return false;
    }
}
