export type HostMutationReason =
    | 'panel_operation_active'
    | 'agent_mutation_active'
    | 'host_lock_busy'
    | 'package_manager_active'
    | 'state_unverified';

/**
 * What holds the operating system's package system (16 Dec 2026), as the
 * Agent names it in closed values: a periodic list refresh, the automatic
 * upgrade, PackageKit, or a package command; the unit and the command only
 * from closed lists; how long it has run, in seconds.
 */
export type PackageManagerHolder = {
    kind: 'list_refresh' | 'automatic_upgrade' | 'packagekit' | 'command';
    unit?: 'apt-daily.service' | 'apt-daily-upgrade.service' | 'packagekit.service';
    command?: string;
    runningSeconds: number;
};

export type HostMutationReadiness =
    | { ready: true }
    | {
        ready: false;
        code: 'HOST_MUTATION_BUSY' | 'HOST_MUTATION_UNAVAILABLE';
        reason: HostMutationReason;
        holder?: PackageManagerHolder;
    };

// The closed values (internal/transport PackageManagerHolderUnits and
// PackageManagerHolderCommands); anything else is dropped.
const holderUnits: Record<string, PackageManagerHolder['kind']> = {
    'apt-daily.service': 'list_refresh',
    'apt-daily-upgrade.service': 'automatic_upgrade',
    'packagekit.service': 'packagekit',
};
const holderCommands = new Set([
    'apt', 'apt-get', 'dpkg', 'dpkg-deb', 'apt.systemd.dai', 'apt-helper', 'pacman', 'makepkg',
    'dnf', 'dnf5', 'yum', 'microdnf', 'rpm', 'rpmdb', 'packagekit', 'pkcon', 'dnfdaemon-server', 'dnfdaemon-serve',
]);

export function decodePackageManagerHolder(payload: unknown): PackageManagerHolder | null {
    if (!payload || typeof payload !== 'object' || Array.isArray(payload)) return null;
    const value = payload as Record<string, unknown>;
    const seconds = value.running_seconds;
    if (typeof seconds !== 'number' || !Number.isInteger(seconds) || seconds < 0) return null;
    const command = value.command === undefined ? undefined : value.command;
    if (command !== undefined && (typeof command !== 'string' || !holderCommands.has(command))) return null;
    if (value.unit !== undefined) {
        if (typeof value.unit !== 'string' || !Object.prototype.hasOwnProperty.call(holderUnits, value.unit)
            || holderUnits[value.unit] !== value.kind) return null;
        return { kind: holderUnits[value.unit], unit: value.unit as PackageManagerHolder['unit'], ...(command ? { command } : {}), runningSeconds: seconds };
    }
    if (value.kind !== 'command' || !command) return null;
    return { kind: 'command', command, runningSeconds: seconds };
}

/**
 * How long the package system must have been held before the update card
 * names its holder: 5 minutes. The longest pause CelikPanel itself allows
 * between automatic re-checks of a waiting change is 5 minutes
 * (cmd/panel dnsPendingPublicationMaxDelay), and the Agent already treats
 * PackageKit's 300 s idle window after a dpkg run as ordinary
 * (cmd/agent packageKitDaemonComm); a list refresh or an ordinary
 * automatic upgrade usually ends well within it, so a holder still running
 * after it is worth naming.
 */
export const PACKAGE_HOLDER_NAMED_AFTER_SECONDS = 300;

/**
 * Two readiness reads that say the same thing: the same state and reason and
 * the same holder, to the minute (the card shows whole minutes).
 */
export function sameHostMutationReadiness(a: HostMutationReadiness, b: HostMutationReadiness): boolean {
    if (a.ready || b.ready) return a.ready === b.ready;
    if (a.reason !== b.reason) return false;
    const key = (r: typeof a) => r.holder
        ? `${r.holder.kind}/${r.holder.unit ?? ''}/${r.holder.command ?? ''}/${Math.floor(r.holder.runningSeconds / 60)}`
        : '';
    return key(a) === key(b);
}

export interface HostMutationReadinessRuntime {
    fetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response>;
    setTimeout(callback: () => void, delay: number): ReturnType<typeof globalThis.setTimeout>;
    clearTimeout(handle: ReturnType<typeof globalThis.setTimeout>): void;
}

export const HOST_MUTATION_READINESS_TIMEOUT_MS = 8000;

const readinessReasons: HostMutationReason[] = [
    'panel_operation_active',
    'agent_mutation_active',
    'host_lock_busy',
    'package_manager_active',
    'state_unverified',
];

export function unverifiedHostMutationReadiness(): HostMutationReadiness {
    return {
        ready: false,
        code: 'HOST_MUTATION_UNAVAILABLE',
        reason: 'state_unverified',
    };
}

export function decodeHostMutationReadiness(payload: unknown): HostMutationReadiness | null {
    if (!payload || typeof payload !== 'object') return null;
    const value = payload as Record<string, unknown>;
    if (value.ready === true) {
        return value.code === undefined && value.reason === undefined ? { ready: true } : null;
    }
    if (value.ready !== false
        || (value.code !== 'HOST_MUTATION_BUSY' && value.code !== 'HOST_MUTATION_UNAVAILABLE')
        || !readinessReasons.includes(value.reason as HostMutationReason)) return null;
    const holder = value.reason === 'package_manager_active' ? decodePackageManagerHolder(value.holder) : null;
    return {
        ready: false,
        code: value.code,
        reason: value.reason as HostMutationReason,
        ...(holder ? { holder } : {}),
    };
}

export async function fetchHostMutationReadiness(
    runtime?: HostMutationReadinessRuntime,
    externalSignal?: AbortSignal,
): Promise<HostMutationReadiness> {
    const request = runtime?.fetch ?? globalThis.fetch;
    const schedule = runtime?.setTimeout ?? globalThis.setTimeout;
    const cancel = runtime?.clearTimeout ?? globalThis.clearTimeout;
    const controller = new AbortController();
    let resolveUnavailable: (value: HostMutationReadiness) => void = () => undefined;
    const unavailable = new Promise<HostMutationReadiness>((resolve) => {
        resolveUnavailable = resolve;
    });
    const abortAndResolveUnavailable = () => {
        controller.abort();
        resolveUnavailable(unverifiedHostMutationReadiness());
    };
    if (externalSignal?.aborted) abortAndResolveUnavailable();
    else externalSignal?.addEventListener('abort', abortAndResolveUnavailable, { once: true });
    const timeout = schedule(
        abortAndResolveUnavailable,
        HOST_MUTATION_READINESS_TIMEOUT_MS,
    );
    try {
        const requestAndDecode = (async (): Promise<HostMutationReadiness> => {
            try {
                const response = await request('/api/v1/host-mutation-readiness', {
                    method: 'GET',
                    cache: 'no-store',
                    credentials: 'same-origin',
                    signal: controller.signal,
                });
                if (!response.ok) return unverifiedHostMutationReadiness();
                return decodeHostMutationReadiness(await response.json()) ?? unverifiedHostMutationReadiness();
            } catch {
                return unverifiedHostMutationReadiness();
            }
        })();
        // Some fetch shims and partially-read response bodies do not reject when
        // their signal is aborted. Racing the complete request+decode path keeps
        // the admission deadline authoritative for every caller.
        return await Promise.race([requestAndDecode, unavailable]);
    } finally {
        cancel(timeout);
        externalSignal?.removeEventListener('abort', abortAndResolveUnavailable);
    }
}

export async function runHostMutationAdmission<T>(
    readReadiness: () => Promise<HostMutationReadiness>,
    onReady: () => Promise<T>,
): Promise<HostMutationReadiness> {
    const readiness = await readReadiness();
    if (readiness.ready) await onReady();
    return readiness;
}
