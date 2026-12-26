import type { TranslationKey } from '../i18n/en';
import type { ServerSetupCheck } from './serverSetup';
import type { ServerSetupExecution } from './serverSetupOperation';

// name: a catalogue key the screen translates into the {check} value.
// command: what the owner runs on the server for this sentence, shown with a copy button.
export interface SetupGuidanceText { key: TranslationKey; values?: Record<string, string>; name?: TranslationKey; command?: string }
// One line per check that is not ready, said before the step list. text is the
// typed sentence (or the could-not-check sentence); without it the screen says
// the check's code in its own words.
export interface SetupCheckLine { check: ServerSetupCheck; text?: SetupGuidanceText }
export interface SetupExecutionGuidance {
    title: TranslationKey;
    messages: SetupGuidanceText[];
    details: SetupGuidanceText[];
    // Shown after the message at checksAt (the sentence that introduces
    // them), still above the step list (2026-10-10).
    checks?: SetupCheckLine[];
    checksAt?: number;
}
const text = (key: TranslationKey, values?: Record<string, string>): SetupGuidanceText => ({ key, values });
const setupLinkCodes = ['server_setup_peer_join_waiting', 'server_setup_peer_names_waiting', 'server_setup_peer_join_changed', 'server_setup_peer_names_clash', 'server_setup_peer_zone_overlap',
    'server_setup_peer_names_outside_domain', 'server_setup_peer_names_invalid', 'server_setup_peer_mail_both', 'server_setup_peer_names_unreachable', 'server_setup_peer_names_unknown',
    'server_setup_dns_publisher_waiting', 'server_setup_dns_publisher_local_waiting', 'server_setup_peer_dkim_zone_waiting', 'server_setup_peer_dkim_publishing',
    'server_setup_peer_dkim_unreachable', 'server_setup_peer_dkim_unknown', 'server_setup_join_certificate_unavailable', 'server_setup_peer_link_missing', 'server_setup_peer_names_bound', 'server_setup_peer_names_final', 'server_setup_peer_names_changed', 'server_setup_peer_join_reopen_required', 'server_setup_peer_version_incompatible', 'server_setup_dns_publisher_refused', 'server_setup_peer_dkim_conflict',
    'server_setup_dns_publisher_peer_busy', 'server_setup_dns_publisher_peer_license', 'server_setup_dns_publisher_peer_unexplained', 'server_setup_dns_publisher_unconfirmed',
    'server_setup_peer_dkim_not_running', 'server_setup_peer_dkim_not_bound', 'server_setup_peer_link_revoked',
    'server_setup_peer_ready_unreachable', 'server_setup_peer_ready_refused', 'server_setup_peer_ready_identity_changed', 'server_setup_plan_changed_by_rejoin', 'server_setup_host_starting', 'server_setup_host_not_started', 'server_setup_systemd_waiting', 'server_setup_systemd_not_answering', 'server_setup_panel_busy', 'server_setup_panel_stayed_busy', 'server_setup_pdns_untested_system', 'server_setup_host_busy', 'server_setup_host_stayed_busy', 'server_setup_dns_records_again', 'mail_tls_sync_host_busy', 'server_setup_agent_not_answering', 'server_setup_peer_dkim_removed', 'server_setup_completion_plan_changed', 'server_setup_completion_unknown', 'server_setup_completion_waiting',
    'server_setup_peer_inspection_unreachable', 'server_setup_peer_inspection_main_agent', 'server_setup_peer_inspection_agent', 'server_setup_peer_inspection_main_pair', 'server_setup_peer_inspection_backup_pair', 'server_setup_peer_inspection_ssh_port', 'server_setup_peer_inspection_failed', 'server_setup_peer_inspection_ssh_unreachable'];

// The run was stopped because its plan was reopened (POST /api/v1/setup/revise,
// cmd/panel/server_setup_revise.go): a known end that is not a failure.
// Plan yeniden acildigi icin durdurulan calisma: hata degil, bilinen bir son.
export const setupPlanReopened = (execution: ServerSetupExecution | null | undefined): boolean =>
    execution?.status === 'failed' && execution.error?.code === 'server_setup_plan_revised';

// The typed reason of a check that needs an action (cmd/panel
// setupMailIdentityCheck, 2026-10-10). Values are re-checked here: an
// unexpected reason or value yields null and the generic sentence is kept.
// Eylem isteyen kontrolun tipli nedeni; beklenmeyen deger genel cumleye duser.
const dnsName = (value: unknown): value is string => typeof value === 'string' && value.length > 0 && value.length <= 253 && /^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$/i.test(value);
const address = (value: unknown): value is string => typeof value === 'string' && value.length <= 64 && /^[0-9a-f:.]+$/i.test(value);
// An unknown check has a typed reason only when the Agent's reverse DNS lookup
// got no answer (reverse_dns_unknown): said as not known, never as missing.
// Bilinmeyen kontrolun tek tipli nedeni yanitsiz ters DNS sorgusudur.
export function setupCheckReasonText(check: ServerSetupCheck): SetupGuidanceText | null {
    if (check.id === 'dns') return setupDNSCheckReasonText(check);
    if (check.id === 'mail_identity_ipv6' && typeof check.reason === 'string') {
        const { hostname, ip, ptr } = (check.vars && typeof check.vars === 'object' ? check.vars : {}) as Record<string, unknown>;
        if (!address(ip)) return null;
        if (check.state === 'unknown') return check.reason === 'reverse_dns6_unknown' ? text('setup.check.mailIdentity6.unknown', { ip }) : null;
        if (check.state !== 'action_required' || !dnsName(hostname)) return null;
        if (check.reason === 'reverse_dns6_mismatch' && dnsName(ptr)) return text('setup.check.mailIdentity6.mismatch', { ip, ptr, hostname });
        return check.reason === 'reverse_dns6_missing' || check.reason === 'reverse_dns6_mismatch' ? text('setup.check.mailIdentity6.missing', { ip, hostname }) : null;
    }
    if (check.id !== 'mail_identity' || typeof check.reason !== 'string') return null;
    const vars = check.vars && typeof check.vars === 'object' && !Array.isArray(check.vars) ? check.vars : {};
    const { hostname, ip, ptr, current, name, resolver, resolvers } = vars as Record<string, unknown>;
    if (check.state === 'unknown') {
        return check.reason === 'reverse_dns_unknown' && address(ip) ? text('setup.check.mailIdentity.reverseDNSUnknown', { ip }) : null;
    }
    if (check.state !== 'action_required') return null;
    if (check.reason === 'mail_name_not_canonical') {
        return dnsName(name) ? text('setup.check.mailIdentity.notCanonical', { name }) : text('setup.check.mailIdentity.notCanonicalUnread');
    }
    if (check.reason === 'server_address_not_public') {
        return address(ip) ? text('setup.check.mailIdentity.address', { ip }) : text('setup.check.mailIdentity.addressMissing');
    }
    if (!dnsName(hostname) || !address(ip)) return null;
    if (check.reason === 'reverse_dns_mismatch') {
        // The resolver that gave the answer, and whether the resolvers
        // disagree (2026-10-15); an older Agent sends neither, and the
        // sentence names no resolver.
        // Yaniti veren cozumleyici ve cozumleyicilerin uyusmadigi; eski Agent
        // ikisini de gondermez.
        if (address(resolver)) {
            const disagree = resolvers === 'disagree';
            if (dnsName(ptr)) return text(disagree ? 'setup.check.mailIdentity.reverseDNSDisagree' : 'setup.check.mailIdentity.reverseDNSFrom', { ip, ptr, hostname, resolver });
            return text(disagree ? 'setup.check.mailIdentity.reverseDNSMissingDisagree' : 'setup.check.mailIdentity.reverseDNSMissingFrom', { ip, hostname, resolver });
        }
        return dnsName(ptr) ? text('setup.check.mailIdentity.reverseDNS', { ip, ptr, hostname }) : text('setup.check.mailIdentity.reverseDNSMissing', { ip, hostname });
    }
    if (check.reason === 'forward_dns_mismatch') return text('setup.check.mailIdentity.forwardDNS', { ip, hostname });
    if (check.reason === 'mail_name_differs') {
        return dnsName(current) ? text('setup.check.mailIdentity.mailName', { current, hostname }) : text('setup.check.mailIdentity.mailNameUnread', { hostname });
    }
    return null;
}
// The final DNS check's typed reason (alpha.114 lab E8): who acts and the
// next action, with the reviewed names. An unexpected reason or a missing
// name keeps the general sentence.
// DNS denetiminin tipli nedeni: kim islem yapar ve sonraki eylem.
const dnsCheckReasons: Record<string, { key: TranslationKey; vars: string[] }> = {
    dns_publisher_missing: { key: 'setup.check.dns.publisherMissing', vars: ['primary'] },
    dns_publisher_unconfirmed: { key: 'setup.check.dns.publisherUnconfirmed', vars: ['primary'] },
    dns_backup_not_serving: { key: 'setup.check.dns.backupNotServing', vars: ['ns1', 'ns2'] },
    dns_setup_changed: { key: 'setup.check.dns.setupChanged', vars: [] },
    dns_engine_not_ready: { key: 'setup.check.dns.engineNotReady', vars: [] },
    dns_engine_stopped: { key: 'setup.check.dns.engineStopped', vars: ['engine', 'unit'] },
    dns_pair_not_ready: { key: 'setup.check.dns.pairNotReady', vars: [] },
    dns_nameservers_not_public: { key: 'setup.check.dns.nameserversNotPublic', vars: ['ns1', 'ns2'] },
};
function setupDNSCheckReasonText(check: ServerSetupCheck): SetupGuidanceText | null {
    const known = typeof check.reason === 'string' ? dnsCheckReasons[check.reason] : undefined;
    if (!known || check.state === 'ready') return null;
    const vars = check.vars && typeof check.vars === 'object' && !Array.isArray(check.vars) ? check.vars as Record<string, unknown> : {};
    const values: Record<string, string> = {};
    for (const name of known.vars) {
        const value = vars[name];
        if (!dnsName(value)) return null;
        values[name] = value;
    }
    return text(known.key, values);
}
const checkNames: Record<string, TranslationKey> = {
    panel_https: 'setup.check.name.panel_https', panel_renewal: 'setup.check.name.panel_renewal', dns: 'setup.check.name.dns',
    firewall: 'setup.check.name.firewall', services: 'setup.check.name.services', mail_tls: 'setup.check.name.mail_tls',
    mail_identity: 'setup.check.name.mail_identity', mail_delivery: 'setup.check.name.mail_delivery',
    mail_identity_ipv6: 'setup.check.name.mail_identity_ipv6',
};
// One line per open check, said the same way wherever a check is listed: the
// run's guidance and the box under "Check requirements again" (2026-10-16).
// Acik kontrol her yerde ayni tipli cumleyle soylenir.
export function setupCheckLine(check: ServerSetupCheck): SetupCheckLine {
    const typed = setupCheckReasonText(check);
    if (typed) return { check, text: typed };
    if (check.state === 'unknown') return { check, text: { key: 'setup.check.notRead', name: checkNames[check.id] || 'setup.check.name.other' } };
    return { check };
}

// What the step list says a step is. A stopped run has no step in progress; a
// final check that waits says whether it waits for the owner, for another
// requirement, or could not be read (D-024, 2026-10-10). A reverse DNS name
// is set at the server provider and then has to reach public DNS, so a final
// check waiting only on it says so instead of "Waiting for you": the owner may
// already have done everything (owner report 2026-10-14). 'finishing' is set
// by the screen alone, after the owner's check saw every check pass and while
// the server completes setup.
// Durmus calismada surmekte olan adim yoktur; bekleyen son denetim neyi
// bekledigini soyler. Ters DNS saglayicida ayarlanir ve yayilmasi beklenir.
export type SetupStepState = 'pending' | 'running' | 'succeeded' | 'failed' | 'stopped' | 'notStarted' | 'waitingOwner' | 'waitingReverseDNS' | 'waitingRequirement' | 'finishing' | 'unconfirmed' | 'unknown';
// The typed reason whose fix is made at the server provider and then spreads
// through public DNS (cmd/panel setupMailIdentityReason).
const reverseDNSWait = (check: ServerSetupCheck) => check.state === 'action_required' && !!setupCheckReasonText(check)
    && ((check.id === 'mail_identity' && check.reason === 'reverse_dns_mismatch') || (check.id === 'mail_identity_ipv6' && ['reverse_dns6_mismatch', 'reverse_dns6_missing'].includes(check.reason || '')));
export function setupStepState(execution: ServerSetupExecution, step: ServerSetupExecution['steps'][number], checks: ServerSetupCheck[] = execution.checks || []): SetupStepState {
    const stopped = execution.status === 'failed';
    if (step.kind === 'verify') {
        if (execution.status === 'waiting' && execution.phase === 'verification') {
            const open = checks.filter(check => check.state !== 'ready' && !check.advisory);
            const typed = open.filter(check => check.state === 'action_required' && setupCheckReasonText(check));
            if (typed.some(check => !reverseDNSWait(check))) return 'waitingOwner';
            if (typed.length > 0) return 'waitingReverseDNS';
            if (open.length > 0 && open.every(check => check.state === 'unknown')) return 'unknown';
            return 'waitingRequirement';
        }
        if (stopped) return execution.phase === 'verification' ? 'stopped' : 'notStarted';
        return execution.phase === 'verification' || execution.status === 'succeeded' ? 'running' : 'pending';
    }
    if (stopped && step.status === 'running') return 'stopped';
    if (stopped && step.status === 'pending') return 'notStarted';
    return step.status;
}
export const setupStepStateLabel: Record<SetupStepState, TranslationKey> = {
    pending: 'setup.operation.pending', running: 'setup.operation.running', succeeded: 'setup.operation.succeeded',
    failed: 'setup.stepState.failed', stopped: 'setup.stepState.stopped', notStarted: 'setup.stepState.notStarted',
    waitingOwner: 'setup.stepState.waitingOwner', waitingReverseDNS: 'setup.stepState.waitingReverseDNS', waitingRequirement: 'setup.verifyWaiting',
    finishing: 'setup.stepState.finishing', unconfirmed: 'setup.stepState.unconfirmed', unknown: 'setup.stepState.unknown',
};

const componentNames: Record<string, string> = { nginx: 'Nginx', 'php-fpm': 'PHP-FPM', mariadb: 'MariaDB', postgresql: 'PostgreSQL', node: 'Node.js', nftables: 'nftables', certbot: 'Certbot', postfix: 'Postfix', dovecot: 'Dovecot', rspamd: 'Rspamd', roundcube: 'Roundcube', bind: 'BIND', pdns: 'PowerDNS', webmail: 'Webmail', 'core-mail': 'Core Mail', 'protected-mail': 'Spam-Protected Mail' };
export const setupComponentName = (id: string): string => componentNames[id] || id;

// Setup review blocker for an owner's directory above the hosting root that
// the web server or the site users cannot pass (native finding P3):
// "server_setup_hosting_root_not_traversable:<mode>:<owner>:<group>:<directory>".
// The directory is last so it is read whole. Anything else yields null.
// Barındırma kökünün üstünde, web sunucusunun ya da site kullanıcılarının
// geçemediği sahip dizini için kurulum inceleme engeli (yerel bulgu P3).
export function setupHostingRootBlockerValues(code: string): Record<string, string> | null {
    const parts = code.split(':');
    if (parts[0] !== 'server_setup_hosting_root_not_traversable' || parts.length < 5) return null;
    const [, mode, owner, group] = parts;
    const directory = parts.slice(4).join(':');
    if (!/^[0-7]{4}$/.test(mode) || !owner || !group || !directory.startsWith('/')) return null;
    return { directory, mode, owner: `${owner}:${group}`, command: `sudo chmod 755 ${directory}` };
}
// A setup step refused with HOST_MUTATION_BUSY carries the Panel's typed reason
// (internal/transport HostMutationReason*), and the reason selects the headline.
// A record written before the reason existed has only the Panel's sentence
// (cmd/panel/httperr.go hostMutationBusyMessages); its opening is the fallback.
// Neither known: the text that covers every reason.
// tests/server-setup-host-busy.test.mjs pins both to the Panel.
// HOST_MUTATION_BUSY ile reddedilen adim tipli nedenini tasir; basligi neden
// secer. Eski kayitta yalniz cumle vardir; cumlenin basi yedek secicidir.
const hostBusyReasons: Record<string, TranslationKey> = {
    package_manager_active: 'setup.blocker.packageBusy',
    agent_mutation_active: 'setup.blocker.changeBusy',
    panel_operation_active: 'setup.blocker.changeBusy',
    host_lock_busy: 'setup.blocker.hostHeld',
};
const hostBusyOpenings: [string, TranslationKey][] = [
    ["This server's package manager is busy", 'setup.blocker.packageBusy'],
    ['Another CelikPanel change is still running', 'setup.blocker.changeBusy'],
    ['Another CelikPanel operation is still running', 'setup.blocker.changeBusy'],
    ['A change that did not finish is still holding this server', 'setup.blocker.hostHeld'],
];
export const setupHostBusyKey = (message = '', reason = ''): TranslationKey =>
    (Object.prototype.hasOwnProperty.call(hostBusyReasons, reason) ? hostBusyReasons[reason] : undefined)
    || hostBusyOpenings.find(([opening]) => message.startsWith(opening))?.[1] || 'setup.blocker.hostBusy';

// A step refused with HOST_MUTATION_BUSY did not fail: the server was doing
// something else. The screen leads with that reason as its one heading, then who
// acts, the next action and how setup resumes, with the action beside the text
// (D-024). It is a wait, or for a held server a caution; never a failure colour.
// HOST_MUTATION_BUSY ile reddedilen adim basarisiz olmadi: sunucu baska bir isle
// mesguldu. Ekran bu nedeni tek baslik olarak one alir; hata rengi kullanilmaz.
export interface SetupHostBusyGuidance {
    title: TranslationKey;
    body: TranslationKey;
    // Waiting does not clear it: the server has to be restarted.
    caution: boolean;
}
export function setupHostBusyGuidance(error?: { code: string; message?: string; reason?: string } | null): SetupHostBusyGuidance | null {
    if (error?.code !== 'HOST_MUTATION_BUSY') return null;
    const body = setupHostBusyKey(error.message, error.reason);
    return { title: `${body}Title` as TranslationKey, body, caution: body === 'setup.blocker.hostHeld' };
}

// A screen passes its localized names (mail profiles, cron) so the guidance
// sentence names the component exactly as the step list above it does.
// Ekran yerel adlari verir; yonlendirme bileseni adim listesiyle ayni adlandirir.
export type SetupComponentNamer = (id: string) => string;

const installSteps = ['preflight', 'package_install', 'configure', 'unit_start', 'verify'] as const;
// Not an install step: the result of the step could not be confirmed.
export const setupResultUnknownStep = 'result_unknown';
const setupSystemdNoAnswerStep = 'systemd_no_answer';
const systemdQuestionCommand = 'systemctl is-system-running';
type InstallStep = typeof installSteps[number];
const mailComponents = ['postfix', 'dovecot', 'rspamd', 'roundcube', 'webmail', 'core-mail', 'protected-mail'];

// An install failure names the component, what stopped, the host's own line,
// who acts and how setup continues, before the step list (D-024).
// Kurulum hatasi bileseni, neyin durdugunu, makinenin kendi satirini, kimin
// ne yapacagini ve kurulumun nasil surecegini adim listesinden once soyler.
function installFailureMessages(execution: ServerSetupExecution, componentName: SetupComponentNamer): SetupGuidanceText[] | null {
    const error = execution.error;
    // CelikPanel could not confirm one step's result (cmd/panel
    // serviceFailureResultUnconfirmed, finding D4-1): nothing on the server is
    // to be checked; the owner starts setup again. The step is named by its own
    // label above and the server's line stays under Technical details.
    // Adımın sonucu doğrulanamadı: sunucuda bakılacak bir şey yok, kurulum yeniden başlatılır.
    if (execution.status === 'failed' && error?.component && error.step === setupResultUnknownStep) {
        return [text('setup.guide.resultUnknown'), text('setup.guide.resultUnknownNext'), text('setup.guide.resultUnknownAgain')];
    }
    // systemd gave no answer before anything was installed (cmd/panel
    // serviceFailureStepSystemdNoAnswer): the package manager is not to blame.
    if (execution.status === 'failed' && error?.component && error.step === setupSystemdNoAnswerStep) {
        return [text('setup.guide.systemdNoAnswer', { component: componentName(error.component) }),
            { key: 'setup.guide.systemdNoAnswerNext', command: systemdQuestionCommand }];
    }
    if (execution.status !== 'failed' || !error?.component || !installSteps.includes(error.step as InstallStep)) return null;
    const step = error.step as InstallStep;
    const component = componentName(error.component);
    const messages = [text(`setup.guide.installFailed.${step}`, { component })];
    if (error.detail) messages.push(text('setup.guide.installFailedDetail', { detail: error.detail }));
    messages.push(text(step === 'package_install' ? 'setup.guide.installFailedAction.package'
        : step === 'unit_start' ? 'setup.guide.installFailedAction.service' : 'setup.guide.installFailedAction.other'));
    messages.push(text('setup.guide.installFailedResume'));
    const failedStep = execution.steps.find(item => item.status === 'failed');
    if (failedStep?.kind === 'mail_profile' || mailComponents.includes(error.component)) messages.push(text('setup.guide.installFailedWithoutMail'));
    return messages;
}

// Why a certificate the setup asked for was not issued (Bag 1, cmd/panel
// certificate_issue_cause.go): the step's code carries the cause the Agent read
// from certbot's report. The sentence says the real cause, who acts and what to
// do; "point this name to this server" only where the name really does not
// reach this server. An address the authority reached is compared with this
// server's addresses; when it cannot be compared (an IPv6 address and no IPv6
// known here) the sentence names both possibilities. Without a cause the
// sentence says it is not known (D-024: failure, prerequisite and unknown stay
// distinct). Null: not a certificate code.
// Sertifika neden alinamadi: gercek neden, kim, ne yapar; bilinmeyen bilinmez.
//
// proven: the setup's own earlier check (its access_dns step for this name)
// saw the name point to this server through public DNS. Then "point it here"
// is never said (correction round, B1): the authority's own lookup differed,
// so every nameserver of the domain is to be checked instead.
const certificateUnknownCodes = ['panel_certificate_issue_failed', 'server_setup_panel_certificate_failed'];
const refusalReasons = ['rate_limited', 'caa', 'rejected_name', 'contact'];
const dnsFailureReasons = ['caa_lookup', 'dnssec'];
const sameAddress = (a: string, b: string) => !!a && !!b && a.toLowerCase() === b.toLowerCase();
export function setupCertificateCause(code: string, domain: string, ip4 = '', ip6 = '', proven = false): SetupGuidanceText | null {
    const [base, ...rest] = code.split(':');
    const detail = rest.join(':');
    const name = domain || '—';
    const ip = ip4 || ip6;
    switch (base) {
        case 'server_setup_certificate_name_unresolved':
            return text(proven ? 'setup.guide.certificate.unresolvedProven' : 'setup.guide.certificate.unresolved', { domain: name, ip: ip || '—' });
        case 'server_setup_certificate_dns_failed':
            return dnsFailureReasons.includes(detail) ? text(`setup.guide.certificate.dns.${detail}` as TranslationKey, { domain: name }) : text('setup.guide.certificate.unknown', { domain: name });
        case 'server_setup_certificate_challenge_failed': {
            const seen = address(detail) ? detail : '';
            const ours = seen.includes(':') ? ip6 : ip4;
            if (seen && ours && !sameAddress(seen, ours)) return text(proven ? 'setup.guide.certificate.elsewhereProven' : 'setup.guide.certificate.elsewhere', { domain: name, seen, ip: ours });
            if (seen && ours) return text('setup.guide.certificate.port80', { domain: name, ip: ours });
            return text('setup.guide.certificate.challenge', { domain: name });
        }
        case 'server_setup_certificate_authority_unreachable':
            return text('setup.guide.certificate.unreachable', { domain: name });
        case 'server_setup_certificate_authority_refused':
            return text(`setup.guide.certificate.refused.${refusalReasons.includes(detail) ? detail : 'other'}` as TranslationKey, { domain: name });
    }
    return certificateUnknownCodes.includes(code) ? text('setup.guide.certificate.unknown', { domain: name }) : null;
}

// The certificate steps' general checks (A/AAAA records, port 80) belong
// only under the causes they can explain (correction round, S6): an unknown
// cause, a failed check on port 80 and a name that does not resolve.
const certificateChecksKeys: readonly string[] = ['setup.guide.certificate.unknown', 'setup.guide.certificate.unresolved', 'setup.guide.certificate.unresolvedProven',
    'setup.guide.certificate.elsewhere', 'setup.guide.certificate.elsewhereProven', 'setup.guide.certificate.port80', 'setup.guide.certificate.challenge'];
export const setupCertificateCauseNeedsChecks = (cause: SetupGuidanceText | null) => !!cause && certificateChecksKeys.includes(cause.key);

// Whether this run's own address check for the name succeeded (the
// access_dns step before each certificate step).
export const setupCertificateNameProven = (execution: Pick<ServerSetupExecution, 'steps'> | null | undefined, domain: string) =>
    !!domain && !!execution?.steps.some(step => step.kind === 'access_dns' && step.target === domain && step.status === 'succeeded');

// The step list's name for a step kind. One server keeping its own DNS has no
// pair to verify, so its readiness step says what it checks (Bag 1).
// Adim adi: tek sunucunun dogrulanacak cifti yoktur.
export function setupStepKindKey(kind: string, standalone: boolean): TranslationKey {
    return (standalone && kind === 'dns_readiness' ? 'setup.kind.dns_readiness.standalone' : `setup.kind.${kind}`) as TranslationKey;
}

// Present reviewed intent separately from observed results. A pending pair proof
// does not establish that the peer is offline, and a lost response is not failure.
// Incelenen amac ile gozlenen sonuc ayridir. Eksik es kaniti esin kapali oldugunu,
// kayip cevap ise islemin basarisiz oldugunu gostermez.
// serverIPv6: this server's IPv6 address when known, to compare with an IPv6
// address the certificate authority reached (Bag 1).
export function setupExecutionGuidance(execution: ServerSetupExecution, componentName: SetupComponentNamer = setupComponentName, serverIPv6 = ''): SetupExecutionGuidance | null {
    if (execution.status === 'succeeded') return null;
    const context = execution.context;
    // One server keeping its own DNS (Bag 1): the server says so, and then
    // no sentence names a paired or backup DNS server.
    const standalone = context?.dns_mode === 'local' && context.dns_topology === 'standalone';
    const current = execution.steps.find(step => step.status === 'failed')
        || execution.steps.find(step => step.status === 'running');
    const phase = ['license', 'verification', 'dns_readiness', 'dns_publisher', 'primary_dns', 'infrastructure_dns', 'access_dns'].includes(execution.phase)
        ? execution.phase : current?.kind || execution.phase;
    const confirming = execution.status === 'running' && execution.error?.code.split(':')[0] === 'server_setup_reconciling';
    // A step at work with nothing reported asks nothing of the owner, so no
    // sentence sends them to a "reported error" that is not there.
    const working = execution.status === 'running' && !execution.error;
    const result: SetupExecutionGuidance = {
        title: execution.status === 'failed' ? 'setup.guide.failedTitle' : confirming ? 'setup.guide.confirmTitle'
            : execution.status === 'waiting' ? 'setup.guide.waitTitle' : 'setup.guide.runningTitle',
        messages: [], details: [],
    };
    if (execution.status === 'failed' && execution.error?.code === 'server_setup_build_changed') {
        result.title = 'setup.guide.buildChangedTitle';
        result.messages.push(text('setup.guide.buildChanged'));
        return result;
    }
    // Reopened for editing: why it stopped, what it was still waiting for when
    // it stopped (as the last check recorded it), and the next action.
    // Duzenleme icin yeniden acildi: neden durdugu, durdugunda neyi bekledigi
    // ve sonraki eylem.
    if (setupPlanReopened(execution)) {
        result.title = 'setup.guide.revisedTitle';
        result.messages.push(text('setup.guide.revised'));
        const open = execution.phase === 'verification' ? (execution.checks || []).filter(check => check.state !== 'ready' && !check.advisory) : [];
        if (open.length > 0) {
            result.messages.push(text('setup.guide.revisedChecks'));
            result.checks = open.map(setupCheckLine);
            result.checksAt = result.messages.length - 1;
        }
        result.messages.push(text('setup.guide.revisedNext'));
        return result;
    }
    if (phase === 'license') {
        result.title = 'setup.licenseWaiting';
        result.messages.push(text('setup.guide.license'));
        return result;
    }
    // An earlier package run was cut off: whichever step met it, the owner
    // runs one command, then starts setup again. The server sends the command
    // (cmd/panel package_repair.go): it finishes that run, installs again the
    // packages the run left half unpacked, or installs the ones it never
    // reached. apt's own line names the first one in every language.
    // Yarıda kalan paket işlemi: hangi adım rastlarsa rastlasın çözüm tek komuttur.
    // The DNS step that waits because of it (cmd/panel withUnfinishedPackagesNow)
    // says the same first: no text about the registrar stands above the reason,
    // and once the packages are finished the setup looks again by itself.
    // Bekleyen DNS adımı da önce bunu söyler; sonra kurulum kendiliğinden bakar.
    if (execution.error?.repair_command) {
        const why = execution.error.reason;
        const waits = execution.status !== 'failed';
        if (waits) result.title = 'setup.guide.waitTitle';
        result.messages.push({ key: why === 'package_reinstall_required' ? 'setup.guide.packageReinstall' : why === 'package_dependencies_missing' ? 'setup.guide.packageMissing' : 'setup.guide.packageInterrupted', command: execution.error.repair_command }, text(waits ? 'setup.guide.packageWaitNext' : 'setup.guide.packageInterruptedNext'));
        // What the package manager itself said stays readable: a program's own
        // failure is a second fact beside "unfinished".
        if (!waits && execution.error.detail) result.details.push(text('setup.guide.installFailedDetail', { detail: execution.error.detail }));
        return result;
    }
    if (execution.status === 'failed' && [execution.error?.detail, execution.error?.message].some(line => line?.includes('dpkg --configure -a'))) {
        result.messages.push({ key: 'setup.guide.packageInterrupted', command: 'sudo dpkg --configure -a' }, text('setup.guide.packageInterruptedNext'));
        return result;
    }
    const installFailure = ['service', 'runtime', 'mail_profile'].includes(phase) ? installFailureMessages(execution, componentName) : null;
    if (installFailure) {
        result.messages.push(...installFailure);
        return result;
    }
    if (confirming) result.messages.push(text('setup.guide.confirm'));
    if (execution.status === 'failed') result.messages.push(text('setup.guide.failed'));
    // The join and the setup link (alpha.114): each wait and refusal has its
    // own sentence; any other code of these steps is still named.
    // Katilma ve kurulum baglantisi: her bekleme ve retin kendi cumlesi var.
    const linkCode = execution.error?.code || '';
    if (setupLinkCodes.includes(linkCode)) {
        // The main DNS server a joined server publishes to is named (E1).
        const server = context?.dns_publisher_host || context?.peer_nameserver || '';
        result.messages.push(text(`setup.v5.wait.${linkCode}` as TranslationKey, server ? { server } : undefined));
        if (execution.status === 'waiting') result.details.push(text('setup.guide.monitoring'));
        return result;
    }
    if (phase === 'peer_join' || phase === 'peer_names') {
        result.messages.push(text('setup.v5.wait.other', { code: linkCode || '—' }));
        return result;
    }

    if (phase === 'access_dns') {
        const domain = current?.kind === 'access_dns' ? current.target : context?.panel_domain;
        const ip = current?.kind === 'access_dns' && current.qualifier ? current.qualifier : context?.access_dns_ip || context?.local_ip;
        if (domain && ip) result.messages.push(text('setup.guide.accessDNSRecord', { domain, ip }));
        if (execution.error?.code === 'server_setup_access_dns_mismatch') result.messages.push(text('setup.guide.accessDNSMismatch'));
        else if (execution.status === 'waiting') result.messages.push(text('setup.guide.accessDNSUnknown'));
        if (context?.dns_mode === 'local' && context.dns_role === 'secondary') {
            // The record requested from the primary over the DNS connection
            // (2026-10-16): what happened first, then the manual record when
            // the owner still has to act. Applied: nothing to do but wait.
            // Birincilden istenen kayit: once ne oldugu, sonra gerekirse elle kayit.
            const peer = context.peer_host_record;
            const outcome = peer?.outcome;
            const primary = context.peer_nameserver || context.peer_ip;
            if (outcome?.status === 'applied') {
                result.messages.push(text(outcome.result === 'present' ? 'setup.guide.peerRecordPresent' : 'setup.guide.peerRecordApplied', { primary, zone: outcome.zone || '' }));
            } else if (outcome?.status === 'refused') {
                const reason = ['REMOTE_DNS_HOST_RECORD_CONFLICT', 'REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE', 'REMOTE_DNS_HOST_RECORD_ADDRESS', 'REMOTE_DNS_HOST_RECORD_ZONE_REVIEW'].includes(outcome.code || '') ? outcome.code! : 'other';
                result.messages.push(text(`setup.guide.peerRecordRefused.${reason}` as TranslationKey, { primary }));
            } else if (outcome?.status === 'unsupported') {
                result.messages.push(text('setup.guide.peerRecordUnsupported', { primary }));
            } else if (outcome?.status === 'unknown') {
                result.messages.push(text('setup.guide.peerRecordUnknown', { primary }));
            } else if (peer && !peer.channel) {
                result.messages.push(text('setup.guide.peerRecordNoChannel', { primary }));
            } else if (peer?.channel) {
                result.messages.push(text('setup.guide.peerRecordAsking', { primary }));
            }
            if (outcome?.status !== 'applied') result.messages.push(text('setup.guide.accessDNSSecondary', { primary: context.peer_nameserver, primaryIP: context.peer_ip }));
            if (domain === context.panel_domain) result.details.push(text('setup.guide.accessDNSPeerPanel'));
        } else if (context?.infrastructure_dns && standalone) {
            result.messages.push(text('setup.guide.accessDNSPreparedStandalone', { zone: context.infrastructure_dns.zone, first: context.local_nameserver, second: context.second_nameserver || '', ip: context.local_ip }));
        } else if (context?.infrastructure_dns) {
            result.messages.push(text('setup.guide.accessDNSPrepared', { zone: context.infrastructure_dns.zone, primary: context.local_nameserver, secondary: context.peer_nameserver }));
        } else result.messages.push(text('setup.guide.accessDNSProvider'));
        result.details.push(text(standalone ? 'setup.guide.standaloneChecks' : context?.dns_mode === 'local' ? 'setup.guide.accessDNSChecks' : 'setup.guide.accessDNSExternalChecks'));
        if (execution.status === 'waiting') result.messages.push(text('setup.guide.accessDNSResume'));
    } else if (phase === 'infrastructure_dns') {
        if (context?.infrastructure_dns) result.messages.push(text('setup.guide.infrastructureDNS', { zone: context.infrastructure_dns.zone }));
        if (execution.error?.code === 'server_setup_infrastructure_dns_unknown') result.messages.push(text('setup.infrastructure.unknown'));
        else if (execution.status === 'waiting') {
            result.messages.push(text(standalone ? 'setup.guide.infrastructureDNSWaitingStandalone' : 'setup.guide.infrastructureDNSWaiting'));
            if (context?.peer_nameserver && context.peer_ip) result.messages.push(text('setup.guide.infrastructureDNSPeer', { peer: context.peer_nameserver, peerIP: context.peer_ip }));
        }
    } else if (phase === 'primary_dns' && context?.dns_mode === 'local') {
        result.messages.push(text('setup.guide.primaryDNSWaiting', { primary: context.peer_nameserver, primaryIP: context.peer_ip }));
        result.details.push(text('setup.guide.nativeDNS'));
        if (execution.status === 'waiting') result.messages.push(text('setup.guide.accessDNSResume'));
    } else if (['dns', 'dns_readiness'].includes(phase) && context?.dns_mode === 'local' && standalone) {
        // One server keeps its own DNS: no pair to verify and nothing to start
        // on another server; the owner's action is at the registrar.
        // Tek sunucu: dogrulanacak cift yok; sahibin isi kayit firmasindadir.
        const values = { local: context.local_nameserver, second: context.second_nameserver || '', localIP: context.local_ip };
        result.messages.push(text('setup.guide.standalone', values), text('setup.guide.standaloneRegistrar', values));
        if (phase === 'dns_readiness') result.messages.push(text('setup.guide.standaloneUnverified'));
        result.details.push(text('setup.guide.standaloneChecks'));
    } else if (['dns', 'dns_readiness'].includes(phase) && context?.dns_mode === 'local') {
        const values = { local: context.local_nameserver, localIP: context.local_ip, peer: context.peer_nameserver, peerIP: context.peer_ip };
        result.messages.push(text(context.dns_role === 'primary' ? 'setup.guide.primary' : 'setup.guide.secondary', values));
        result.messages.push(text(context.dns_role === 'primary' ? 'setup.guide.startSecondary' : 'setup.guide.startPrimary', values));
        if (phase === 'dns_readiness') result.messages.push(text('setup.guide.pairUnverified'));
        result.details.push(text('setup.guide.pairChecks'), text('setup.guide.nativeDNS'));
        if (context.dns_role === 'secondary' && ['manual', 'panel'].includes(context.dns_hosting_management)) result.details.push(text(context.dns_hosting_management === 'manual'
            ? 'setup.guide.manualRecords' : 'setup.guide.automaticRecords'));
    } else if (phase === 'dns_publisher') {
        result.messages.push(text('setup.guide.publisher'));
    } else if (phase === 'dns' && context?.dns_mode === 'existing') {
        result.messages.push(text('setup.guide.existingDNS'));
    } else if (['panel_certificate', 'mail_certificate'].includes(phase)) {
        // The real cause, never a guessed one (Bag 1). A stop without a known
        // cause says so; a running request names no prerequisite at all.
        const domain = (phase === 'mail_certificate' ? context?.mail_hostname : context?.panel_domain) || '';
        const code = execution.error?.code || '';
        if (execution.status === 'failed') {
            // The clock and a busy server say their own reason above; any other
            // stop without a coded cause is said as not known.
            const own = code === 'server_setup_certificate_clock_skew' || code === 'HOST_MUTATION_BUSY';
            const cause = setupCertificateCause(code, domain, context?.access_dns_ip || context?.local_ip || '', serverIPv6, setupCertificateNameProven(execution, domain))
                || (own ? null : text('setup.guide.certificate.unknown', { domain: domain || '—' }));
            if (cause) result.messages.push(cause);
            if (setupCertificateCauseNeedsChecks(cause)) result.details.push(text('setup.guide.certificateChecks'));
        } else if (domain && execution.status === 'running') {
            // Only while the request itself runs (correction round, S5): a step
            // that waits (a busy server, a licence not verified) keeps the
            // reason of that wait, said by its own line.
            result.messages.push(text('setup.guide.certificateRequesting', { domain }));
        }
    } else if (phase === 'dns' && context?.dns_mode === 'external') {
        const domain = context.panel_domain;
        if (domain) result.messages.push(text('setup.guide.certificateDNS', { domain }));
        result.details.push(text('setup.guide.certificateChecks'));
    } else if (phase === 'mail_enrollment') {
        const code = execution.error?.code;
        // Busy past its bound (2026-10-30): the owner acts, so it is titled as such.
        if (code === 'server_setup_mail_enrollment_host_busy') result.title = 'setup.guide.failedTitle';
        const key = code === 'server_setup_mail_enrollment_host_busy' ? 'setup.guide.mailEnrollmentHostBusy'
            : code === 'server_setup_mail_enrollment_not_recorded' ? 'setup.guide.mailEnrollmentUnrecorded'
            : code === 'server_setup_mail_enrollment_rollback' ? 'setup.guide.mailEnrollmentRollback'
            : code === 'server_setup_mail_enrollment_running' ? 'setup.guide.mailEnrollmentRecorded'
                : execution.status === 'failed' ? 'setup.guide.mailEnrollmentFailed' : 'setup.guide.mailEnrollmentUnknown';
        result.messages.push(text(key));
    } else if (['service', 'runtime', 'mail_profile'].includes(phase)) {
        result.messages.push(text(working ? 'setup.guide.componentRunning' : 'setup.guide.component'));
    } else if (phase === 'firewall') {
        result.messages.push(text('setup.guide.firewall'));
    } else if (phase === 'queued' && execution.status === 'running' && !current) {
        // Accepted, first step not begun yet: the run's own first step is named
        // (ServerSetup), not the generic "no specific requirement" (set18 O1).
        // Kabul edildi, ilk adim henuz baslamadi: genel cumle yerine ilk adim.
        result.messages.push(text('setup.guide.queued'));
    } else if (phase === 'verification') {
        // The reason, who acts and the next action are said before the step
        // list and are not folded away (D-024, owner report 2026-10-10): the
        // lead, one line per open check, its general help, then how it resumes.
        // Neden, kimin islem yapacagi ve sonraki eylem adim listesinden once,
        // katlanmadan soylenir.
        const open = (execution.checks || []).filter(check => check.state !== 'ready' && !check.advisory);
        result.messages.push(text(execution.status === 'waiting' ? 'setup.guide.verificationWaiting' : open.length > 0 ? 'setup.guide.verification' : 'setup.guide.verificationRunning'));
        if (open.length > 0) { result.checks = open.map(setupCheckLine); result.checksAt = 0; }
        const codes = new Set<string>();
        for (const check of open) {
            if (setupCheckReasonText(check)) continue;
            const key: TranslationKey = check.id === 'dns' ? (standalone ? 'setup.guide.standaloneChecks' : 'setup.guide.pairChecks')
                : check.id === 'mail_identity' || check.id === 'mail_identity_ipv6' ? 'setup.guide.mailIdentity'
                    : check.id === 'mail_delivery' ? 'setup.guide.mailDelivery'
                        : ['panel_https', 'panel_renewal', 'mail_tls'].includes(check.id) ? 'setup.guide.certificateChecks'
                            : check.id === 'firewall' ? 'setup.guide.firewall' : 'setup.guide.checkUnknown';
            // External DNS does not require a local peer or a transfer policy.
            // Harici DNS yerel es veya aktarim ilkesi gerektirmez.
            const actual = check.id === 'dns' && context?.dns_mode === 'existing' ? 'setup.guide.existingDNS'
                : check.id === 'dns' && context?.dns_mode !== 'local' ? 'setup.guide.externalChecks' : key;
            if (!codes.has(actual)) result.messages.push(text(actual));
            codes.add(actual);
        }
        // A reverse DNS change made at the provider takes time to reach public
        // DNS; once made, nothing more is needed in CelikPanel (2026-10-14).
        // Saglayicidaki ters DNS degisikligi genel DNS'e zamanla ulasir.
        if (open.some(reverseDNSWait)) result.messages.push(text('setup.guide.reverseDNSPropagation'));
        // Past its bound the wait is said as overdue: the owner acts now (E8).
        if (execution.status === 'waiting' && execution.error?.code === 'server_setup_verification_overdue') {
            result.title = 'setup.guide.failedTitle';
            result.messages.push(text('setup.guide.verificationOverdue'));
        } else if (execution.status === 'waiting') result.messages.push(text('setup.guide.verificationResume'));
    }
    if (result.messages.length === 0) result.messages.push(text(working && current ? 'setup.guide.running' : 'setup.guide.unknown'));
    if (execution.status === 'running' || (execution.status === 'waiting' && ['dns_readiness', 'dns_publisher', 'access_dns', 'primary_dns', 'infrastructure_dns'].includes(phase))) {
        result.details.push(text('setup.guide.monitoring'));
    }
    return result;
}
