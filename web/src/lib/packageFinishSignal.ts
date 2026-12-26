// Whether the question or the progress window of "Finish" is open, and how
// many times a press has found that nothing is unfinished any more, for the
// parts of a page that did not open it (26 December 2026): a failure message
// that offers the same button stood above that window on a phone, and stayed
// when the work was done. Nothing here asks the server.
// "Tamamla" penceresi açık mı ve iş bitti mi: onu açmayan öteki parçalar için.
import { useSyncExternalStore } from 'react';

export interface PackageFinishSignal { open: boolean; finished: number }

let signal: PackageFinishSignal = { open: false, finished: 0 };
const listeners = new Set<() => void>();
const set = (next: PackageFinishSignal) => {
    signal = next;
    for (const listener of [...listeners]) listener();
};

export const packageFinishOpened = () => set({ ...signal, open: true });
export const packageFinishClosed = (finished: boolean) => set({ open: false, finished: signal.finished + (finished ? 1 : 0) });

const subscribe = (listener: () => void) => {
    listeners.add(listener);
    return () => { listeners.delete(listener); };
};
export const usePackageFinishSignal = (): PackageFinishSignal => useSyncExternalStore(subscribe, () => signal, () => signal);
