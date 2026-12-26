import type { TranslationKey } from '../i18n/en';
import type { ApiError } from './apiError';

// A failure whose step result CelikPanel could not confirm (cmd/panel
// serviceFailureResultUnconfirmed; ComponentOperation's operationError gives
// it no code and the reason 'result_unknown') says to start the installation
// again, with the server's line under Details. Every other failure keeps its
// own words (undefined).
// Sonucu doğrulanamayan adım yeniden başlatmayı söyler; öteki hatalar kendi sözlerini korur.
export function operationFailureSentence(failure: ApiError): TranslationKey | undefined {
    if (failure.code) return undefined;
    if (failure.reason === 'package_manager_interrupted') return 'services.operation.packageInterrupted';
    if (failure.reason === 'package_reinstall_required') return 'services.operation.packageReinstall';
    if (failure.reason === 'package_dependencies_missing') return 'services.operation.packageMissing';
    if (failure.reason === 'systemd_no_answer') return 'services.operation.systemdNoAnswer';
    return failure.reason === 'result_unknown' ? 'services.operation.resultUnknown' : undefined;
}

// The one command the sentence above names, shown under it with its copy
// button. For a package installation that was cut off it is the second way:
// "Finish" stands before it (components/PackageFinish.tsx).
// Cümlenin söylediği tek komut; yarım kalan paketlerde Tamamla’dan sonraki ikinci yoldur.
export function operationFailureCommand(failure: ApiError): string | undefined {
    // Changes held until an unfinished installation is finished (cmd/panel startup_packages.go).
    if (failure.code === 'SUBSYSTEM_DEGRADED' && failure.reason === 'unfinished_packages') return failure.vars?.command;
    if (failure.code) return undefined;
    if (failure.reason === 'systemd_no_answer') return 'systemctl is-system-running';
    if (failure.reason === 'package_manager_interrupted') return failure.vars?.command ?? 'sudo dpkg --configure -a';
    if (failure.reason === 'package_reinstall_required' || failure.reason === 'package_dependencies_missing') return failure.vars?.command;
    return undefined;
}

// WireGuard itself is installed; what is left is its user list (cmd/panel
// vpnUsersAfterInstallFailure). The window must not say "installation failed".
// WireGuard kuruldu; kalan, kullanıcı listesidir.
const INSTALLED_STEP_LEFT = new Set(['vpn_users_not_applied', 'vpn_users_held']);
export function installedStepLeft(code: string | undefined): boolean {
    return code !== undefined && INSTALLED_STEP_LEFT.has(code);
}

interface OperationObservation {
    status: string;
    phase: string;
    error?: unknown;
}

export interface ComponentOperationGuidance {
    statusKey?: TranslationKey;
    hintKey: TranslationKey;
    failed: boolean;
}

// A lost connection is not evidence that installation is still running. A
// recorded failure must stay visible while the separate state scan retries.
// Baglanti kaybi kurulumun surdugunu kanitlamaz. Kaydedilmis hata, ayri durum
// taramasi yeniden denenirken gorunur kalmalidir.
export function componentOperationGuidance(
    operation: OperationObservation | null,
    interrupted: boolean,
    recovering: boolean,
    refreshing: boolean,
    /** The state check is refused because the server agent holds every change (reason agent_held). */
    agentHeld = false,
): ComponentOperationGuidance {
    if (operation?.status === 'failed') {
        if (agentHeld) return { statusKey: 'services.operation.held', hintKey: 'services.operation.heldHint', failed: true };
        const code = (operation.error as { code?: unknown } | null | undefined)?.code;
        const stepLeft = installedStepLeft(typeof code === 'string' ? code : undefined);
        return {
            statusKey: stepLeft ? 'services.operation.stepLeftChecking' : 'services.operation.failedChecking',
            hintKey: interrupted
                ? stepLeft ? 'services.operation.uncertainHint' : 'services.operation.failedConnectionHint'
                : 'services.operation.failedCheckingHint',
            failed: true,
        };
    }
    if (interrupted || recovering) {
        return {
            statusKey: interrupted
                ? 'services.operation.reconnecting'
                : 'services.operation.recoveringRequest',
            hintKey: 'services.operation.uncertainHint',
            failed: false,
        };
    }
    if (refreshing || operation?.status === 'succeeded') {
        return {
            statusKey: 'services.operation.refreshing',
            hintKey: 'services.operation.verifyingHint',
            failed: false,
        };
    }
    return { hintKey: 'services.operation.backgroundHint', failed: false };
}

const phaseKeys: Record<string, TranslationKey> = {
    queued: 'services.operation.phase.queued',
    running: 'services.operation.phase.running',
    preflight: 'services.operation.phase.preparing',
    preparing: 'services.operation.phase.preparing',
    downloading: 'services.operation.phase.downloading',
    installing: 'services.operation.phase.installing',
    configuring: 'services.operation.phase.configuring',
    starting: 'services.operation.phase.starting',
    verifying: 'services.operation.phase.verifying',
    scanning: 'services.operation.phase.scanning',
    syncing: 'services.operation.phase.syncing',
    syncing_dns: 'services.operation.phase.syncing_dns',
    firewall_waiting: 'services.operation.phase.firewall_waiting',
    package_manager_waiting: 'services.operation.phase.package_manager_waiting',
    panel_busy: 'services.operation.phase.panel_busy',
    panel_stayed_busy: 'services.operation.phase.panel_stayed_busy',
    // alpha.145 lab, D1: the row of a change whose end the panel is recording
    // after it lost contact with its agent, or could not record.
    settling_contact: 'services.operation.phase.settling_contact',
    settling_recording: 'services.operation.phase.settling_recording',
    unsettled: 'services.operation.phase.unsettled',
    // 26 Dec 2026: the server restarted during the change and its agent has
    // not decided yet what became of it; the panel asks again by itself.
    startup_deciding: 'services.operation.phase.startup_deciding',
    finalizing: 'services.operation.phase.finalizing',
    'mail-stack': 'services.operation.phase.configuring',
    submission: 'services.operation.phase.configuring',
    'dkim-signing': 'services.operation.phase.configuring',
    'search-index': 'services.operation.phase.configuring',
};

export function componentOperationPhaseKey(phase: string): TranslationKey {
    // Mail profiles prefix a known phase with their profile and component IDs.
    // Posta profilleri bilinen asamanin onune profil ve bilesen kimliklerini ekler.
    const profile = /^profile\/(core-mail|webmail|protected-mail)\/(?:[a-z0-9-]+\/)?([a-z_\-]+)$/.exec(phase);
    const key = profile ? profile[2] : phase;
    return Object.prototype.hasOwnProperty.call(phaseKeys, key) ? phaseKeys[key] : 'services.operation.running';
}

// alpha.145 lab, D1: the sentence of a row that is being settled after the
// panel lost contact with its agent (it ends by itself), or that could not be
// (the server owner's step), or that waits for a short package task before it
// starts; null for every other phase. Every screen that
// follows a server change says it instead of a bare "in progress".
// Ayarlanan ya da ayarlanamayan satırın cümlesi; başka aşamada null.
export function settlePhaseKey(phase: string | undefined | null): TranslationKey | null {
    switch (phase) {
        case 'settling_contact':
        case 'settling_recording':
        case 'unsettled':
        case 'startup_deciding':
        case 'package_manager_waiting':
            return phaseKeys[phase];
        default:
            return null;
    }
}

// alpha.123 (D-045): the server-side remove-together operation, as its lock
// says it: the step it is on ("removing:phppgadmin"), who acts (nobody) and
// how it resumes (it goes on on the server, and after a restart by itself).
// Sunucudaki birlikte kaldırma işleminin adımı, kimin yapacağı, nasıl sürdüğü.
export const REMOVE_TOGETHER_KIND = 'service_remove_together';
// alpha.124: install-together says the component it is installing now.
export const INSTALL_TOGETHER_KIND = 'service_install_together';

export function removalOperationPhase(phase: string): { key: TranslationKey; name: string } {
    const settle = settlePhaseKey(phase);
    if (settle) return { key: settle, name: '' };
    if (phase.startsWith('removing:')) return { key: 'services.operation.phase.removing', name: phase.slice(9) };
    if (phase === 'setting:malware_schedule') return { key: 'services.operation.phase.removeSetting', name: '' };
    if (phase.startsWith('firewall')) return { key: 'services.operation.phase.syncing', name: '' };
    return { key: 'services.operation.starting', name: '' };
}
