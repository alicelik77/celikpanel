// The browser's storage, reached so that a browser that blocks site data never
// breaks a page: reaching localStorage or sessionStorage itself, and each
// getItem, setItem and removeItem, can throw there (SecurityError), and a full
// storage refuses a write (QuotaExceededError). Unreachable storage reads as
// empty and a write that did not happen says so; what was asked for still
// works for this visit. Every storage use outside a try block goes through
// here (tests/browser-storage-guard.test.mjs).
//
// Tarayıcı deposu: site verisi engellenmiş tarayıcıda hiçbir sayfa bozulmaz;
// ulaşılamayan depo boş okunur, yazılamayan yazma false döner.

export type StorageKind = 'local' | 'session';

export function storageArea(kind: StorageKind): Storage | null {
    try {
        return (kind === 'local' ? globalThis.localStorage : globalThis.sessionStorage) ?? null;
    } catch {
        return null;
    }
}

export function storageGet(kind: StorageKind, key: string): string | null {
    try {
        return storageArea(kind)?.getItem(key) ?? null;
    } catch {
        return null;
    }
}

export function storageSet(kind: StorageKind, key: string, value: string): boolean {
    try {
        const area = storageArea(kind);
        area?.setItem(key, value);
        return !!area;
    } catch {
        return false;
    }
}
