// Keeps the test run's log readable and fast: the mounted screen tests load
// compiled modules from data: addresses, and a warning's component stack then
// names each frame with the WHOLE module as base64 (one line of more than a
// megabyte). The CI log reader needed about half an hour for one such line, so
// a five-minute test run took two and a half hours (16 December 2026). Every
// console line a test file prints has such an address shortened to its first
// characters; nothing else of a message changes, and no message is dropped.
// Loaded for every test file through `node --import` (package.json, "test").
//
// Test günlüğünü okunur ve hızlı tutar: data: adresleri kısaltılır, hiçbir
// ileti atılmaz.

const moduleAddress = /data:text\/javascript;base64,[A-Za-z0-9+/=]{64,}/g;

export function shortenModuleAddresses(value) {
    if (typeof value === 'string') {
        return value.replace(moduleAddress, (found) => `${found.slice(0, 44)}...`);
    }
    if (value instanceof Error && typeof value.stack === 'string' && moduleAddress.test(value.stack)) {
        moduleAddress.lastIndex = 0;
        try {
            value.stack = shortenModuleAddresses(value.stack);
        } catch {
            // A frozen error keeps its stack.
        }
    }
    moduleAddress.lastIndex = 0;
    return value;
}

for (const level of ['error', 'warn', 'log', 'info', 'debug']) {
    const original = console[level];
    if (typeof original !== 'function' || original.shortensModuleAddresses) continue;
    const guarded = (...args) => original.apply(console, args.map(shortenModuleAddresses));
    guarded.shortensModuleAddresses = true;
    console[level] = guarded;
}
