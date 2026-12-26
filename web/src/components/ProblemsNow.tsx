import { useCallback, useEffect, useState } from 'react';
import { AlertTriangle, Bell, CheckCircle2, XCircle } from 'lucide-react';
import { Link } from '../router';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { apiErrorText, readApiError, type ApiError } from '../lib/apiError';
import { readServiceActionNote } from '../lib/serviceActionNote';
import { componentName } from '../lib/componentName';
import { sizeWord } from './kit/words';
import { invalidate, readRemote, useInvalidation, useRemote } from '../lib/remote';
import { startVisibleReads } from '../lib/visibleReads';
import { Button } from './ui';
import { isServiceActionOutcome, ServiceActionNotice } from './ServiceActionNotice';
import { showToast } from './Toast';
import { confirmAction, followOperation } from '../lib/confirmAction';
import { autoMoveLineKey, autoMoveReasonKey, siteStoppedLines, sitesStoppedTitle, unappliedKey, unappliedVars, withSiteLimitsLane, type SiteStoppedItem } from '../i18n/siteLimitsLane';
import { useDbLimitsWords, type DbLimitsSay } from '../i18n/dbLimits';
import type { DbLimitsWordKey } from '../i18n/dbLimitsWords/en';

// "Problems now" (alpha.126, Monitoring stage 1; D-024). One list at the top
// of Monitoring and on the Dashboard, computed on the server only from what
// the panel already reads (cmd/panel/monitoring_problems.go). Each item says
// what is wrong, who acts and how it clears, with the one next action beside
// it: Start for a stopped service (the same request and the same outcome
// notice as the component's own page), otherwise a link to the screen where
// it is done. What could not be checked is said in one quiet line, never
// drawn as "no problem". The list reads again every minute and whenever a
// component or a domain changes; reading it never changes anything.
//
// "Şu anki sorunlar": İzleme'nin üstünde ve Gösterge Paneli'nde tek liste.
// Her kalem neyin yanlış olduğunu, kimin işlem yapacağını ve nasıl
// kalkacağını söyler; yanında tek sonraki eylem durur. Bakılamayan şey "sorun
// yok" diye çizilmez. Liste her dakika ve bir bileşen ya da alan adı
// değişince yeniden okunur; okumak hiçbir şeyi değiştirmez.

export const PROBLEMS_URL = '/api/v1/metrics/problems';
const REFRESH_MS = 60_000;

export type ProblemKind =
    | 'service_stopped'
    | 'disk_full'
    | 'certificate_expired'
    | 'certificate_renewal_failed'
    | 'certificate_expiring'
    | 'memory_sustained'
    | 'cpu_sustained'
    | 'mail_queue_deferred'
    | 'security_updates'
    | 'site_down'
    | 'site_certificate'
    | 'service_restarting'
    | 'name_overlap'
    | 'name_server_reserved'
    | 'node_port_reserved'
    | 'tool_account_failed'
    | 'tool_account_owner_config'
    | 'stock_pool_in_use'
    | 'stock_pool_owner_changed'
    | 'site_crontab_outside'
    | 'site_at_jobs'
    | 'at_allow_lists_sites'
    | 'at_directory_accounts'
    | 'at_not_closed'
    | 'tool_down'
    | 'stock_pool_not_put_back'
    | 'stock_pool_failed'
    | 'stock_pool_unknown'
    | 'stock_pool_owner_restored'
    | 'at_owner_removed'
    | 'site_crontab_unreadable'
    | 'postgresql_databases_open'
    | 'mail_signing'
    | 'mail_autoresponder_foreign'
    | 'postgresql_databases_unreadable'
    | 'webmail_address_kept'
    | 'webmail_address_refused'
    | 'webmail_address_waiting'
    | 'webmail_cannot_send'
    | 'service_operation_unsettled'
    | 'site_memory_repeated'
    | 'site_tasks_repeated'
    | 'disk_limits_counted'
    | 'site_limits_unsupported'
    | 'site_limits_unapplied'
    | 'site_memory_default'
    | 'site_move_kept'
    | 'database_limits_unapplied'
    | 'site_auto_move_failed'
    | 'site_auto_move_unread'
    | 'cron_allow_lists_sites'
    | 'cron_not_closed'
    | 'cron_owner_removed'
    | 'site_crontab_returned'
    | 'site_crontab_by_site'
    | 'site_tasks_held'
    | 'site_lingering'
    | 'linger_owner_removed'
    | 'linger_not_closed'
    | 'site_user_manager_open'
    | 'database_remote_filter_timer'
    | 'database_remote_filter_timer_uncorrected'
    | 'database_remote_filter_timer_unreadable'
    | 'dbtools_port_panel'
    | 'dbtools_port_site'
    | 'dbtools_port_other'
    | 'dbtools_port_unchecked'
    | 'dbtools_firewall'
    | 'dbtools_server_key'
    | 'dbtools_server_owner_config'
    | 'dbtools_server_nginx_owner'
    | 'dbtools_server_failed'
    | 'dbtools_server_key_write'
    | 'site_php_stopped'
    | 'site_php_socket_unsafe'
    | 'site_php_socket_earlier'
    | 'site_php_owner_file'
    | 'postgresql_role_account'
    | 'reach_not_installed'
    | 'reach_missing'
    | 'reach_not_loadable'
    | 'reach_turned_off'
    | 'reach_file_changed'
    | 'reach_owner_file_broken'
    | 'reach_entry_failed'
    | 'reach_not_run'
    | 'reach_off_loaded'
    | 'reach_kept_sets_missing'
    | 'reach_start_refused'
    | 'reach_owner_entry_unused'
    | 'reach_seen'
    | 'reach_seen_more'
    | 'reach_seen_scan'
    | 'reach_syncookies_always'
    | 'reach_web_account'
    | 'reach_wide_listen'
    | 'reach_low_port_start'
    | 'reach_ports_unproven'
    | 'reach_seen_full'
    | 'reach_local_range_low'
    | 'reach_unsupported'
    | 'reach_not_in_place'
    | 'vpn_forward_owner_changed'
    | 'vpn_forward_failed'
    | 'vpn_forward_removed'
    | 'vpn_forward_unloaded'
    | 'vpn_forward_unknown'
    | 'site_address_block'
    | 'mail_delivery_blocked'
    | 'mail_virus_scan'
    | 'mail_remote'
    | 'site_view';

// S4 R1 second fix round: the administrator's "close it again" runs on the
// panel; the window follows it with reads only.
const RECLOSE_URL = '/api/v1/metrics/side-doors/reclose';
// Third fix round: the panel keeps the last result with its time, also over
// a restart; one a restart cut is "unknown".
type RecloseStatus = { target?: string; version?: string; running?: boolean; closed?: boolean; unknown?: boolean; error_kind?: string; error?: string; at?: string };
const RECLOSE_POLL_MS = 2000;
const RECLOSE_FOLLOW_MS = 25 * 60 * 1000;

const KINDS: readonly ProblemKind[] = [
    'service_stopped', 'disk_full', 'certificate_expired', 'certificate_renewal_failed', 'certificate_expiring',
    'memory_sustained', 'cpu_sustained', 'mail_queue_deferred', 'security_updates',
    // alpha.127: website checks and a service that keeps restarting.
    'site_down', 'site_certificate', 'service_restarting',
    // Security release (20 November 2026): names and Node.js ports held
    // before the one name rule.
    'name_overlap', 'name_server_reserved', 'node_port_reserved',
    // S4 R1: the tools' own accounts and the distribution's PHP-FPM pool.
    'tool_account_failed', 'tool_account_owner_config', 'stock_pool_in_use', 'stock_pool_owner_changed',
    // S4 R1: jobs a site's own code can make outside CelikPanel.
    'site_crontab_outside', 'site_at_jobs', 'at_allow_lists_sites', 'at_directory_accounts', 'at_not_closed',
    // S4 R1 fix round: a tool that does not answer, the stock pool's other
    // states, the server owner's undo and an unreadable crontab.
    'tool_down', 'stock_pool_not_put_back', 'stock_pool_failed', 'stock_pool_unknown', 'stock_pool_owner_restored',
    'at_owner_removed', 'site_crontab_unreadable',
    // 20 Nov 2026 (S1b): PostgreSQL databases every account can enter.
    'postgresql_databases_open',
    // 20 Nov 2026: mail signed only for the sender's own domain.
    'mail_signing',
    // 22 Nov 2026: an out-of-office reply still answering from an address
    // that is no longer the mailbox's own.
    'mail_autoresponder_foreign',
    // 22 Nov 2026: PostgreSQL databases the hourly checks could not read.
    'postgresql_databases_unreadable',
    // alpha.144: webmail's address still in its earlier form (owner's file,
    // or a rewrite nginx's test put back).
    'webmail_address_kept', 'webmail_address_refused',
    // 20 Dec 2026: the panel giving webmail its address waits for the server owner.
    'webmail_address_waiting',
    // alpha.145 lab, D1: a server change whose end the panel could not record.
    'service_operation_unsettled',
    // S4 R2a: a site that keeps reaching its limits; disk limits counted, not enforced.
    'site_memory_repeated', 'site_tasks_repeated', 'disk_limits_counted',
    // alpha.150 (D-048): sites are moved into their limits by themselves; a
    // site whose move did not bring it inside, with Try again.
    'site_auto_move_failed',
    // alpha.150 fix round G2: the panel could not read the sites for an hour.
    'site_auto_move_unread',
    // S4 R2a: this server cannot enforce a site's limits at all.
    'site_limits_unsupported',
    // S4 R2a second fix round: a change of limits that did not reach every
    // site; a default memory limit fixed for the server's earlier memory.
    'site_limits_unapplied', 'site_memory_default',
    // S4 R2a third fix round: a move whose put-back did not complete.
    'site_move_kept',
    // alpha.149: database users the database limits did not reach.
    'database_limits_unapplied',
    // alpha.145: webmail's configuration still sends without encryption.
    'webmail_cannot_send',
    // S4 R2b: cron.allow, a crontab that came back, lingering.
    'cron_allow_lists_sites', 'cron_not_closed', 'cron_owner_removed', 'site_crontab_returned',
    // S4 R2b fix round: a crontab the site's own code can have made; tasks
    // held for want of the site's limits file.
    'site_crontab_by_site', 'site_tasks_held',
    'site_lingering', 'linger_owner_removed', 'linger_not_closed',
    // S4 R2b second fix round: site accounts whose own service manager can
    // start (a move that could not be settled is site_move_kept, alpha.150).
    'site_user_manager_open',
    // alpha.151: the remote database filter's timer the server's owner changed
    // keeps the boot ordering cycle; fix round: CelikPanel's earlier text it
    // could not correct, and a timer file that cannot be read.
    'database_remote_filter_timer',
    'database_remote_filter_timer_uncorrected',
    'database_remote_filter_timer_unreadable',
    // Slice B1: the database tools' port 1924, held by the panel itself, a
    // Node.js site or another program, and CelikPanel's firewall for it.
    'dbtools_port_panel', 'dbtools_port_site', 'dbtools_port_other', 'dbtools_port_unchecked', 'dbtools_firewall',
    // Slice C2: the database tools' local server that still answers every
    // local account, or whose key the panel cannot use; Try again.
    'dbtools_server_key', 'dbtools_server_owner_config', 'dbtools_server_nginx_owner', 'dbtools_server_failed',
    // C2 third fix round: the key file could not be written (a full or read-only disk).
    'dbtools_server_key_write',
    // R3a part 5: a site's own PHP service that does not run (its words: the
    // screen part sitePHPService).
    'site_php_stopped',
    // R3a fix round: such a service's socket folder is not as it made it.
    'site_php_socket_unsafe',
    // R3a second fix round: its configuration from an earlier test build.
    'site_php_socket_earlier',
    // R3a fix round: such a service runs from a file the owner changed (its
    // words: the screen part sitePHPChange).
    'site_php_owner_file',
    // R4a: a site whose system account is another subscription's PostgreSQL
    // user, which PostgreSQL lets in without a password.
    'postgresql_role_account',
    // R4a: the reach table (what websites may reach on this server), with Try again.
    'reach_not_installed', 'reach_missing', 'reach_not_loadable', 'reach_turned_off', 'reach_file_changed',
    'reach_owner_file_broken', 'reach_entry_failed',
    // R4a fix round: the step that never ran, the owner's "off" with the table still loaded (Turn on again),
    // the owner's file without CelikPanel's sets, a refused program start, an owner entry no site has.
    'reach_not_run', 'reach_off_loaded', 'reach_kept_sets_missing', 'reach_start_refused', 'reach_owner_entry_unused',
    // Per site and port, what the table refused in the last 24 hours, how many more (review L-B2),
    // and a site that tried many ports (second boundary review, B-1).
    'reach_seen', 'reach_seen_more', 'reach_seen_scan',
    // Second boundary review: this server's own settings the table depends on (administrator lines).
    'reach_syncookies_always',
    // A program running as the web server's account, a site listening on ports not its own, a lowered
    // unprivileged start (second boundary review S-4, S-5, S-6).
    'reach_web_account', 'reach_wide_listen', 'reach_low_port_start',
    // Third fix round (N-S2): a site limited without its programs' ports (the second kind of "entry failed").
    'reach_ports_unproven',
    // Fifth fix round (S-5): the list of refused attempts nearly full; (S-2) the local port range
    // starting at or below a fixed closed port.
    'reach_seen_full', 'reach_local_range_low',
    // Fix round 7: no nftables on this server, so the table cannot be put in place (with Try again).
    'reach_unsupported',
    // Fix round 8: after the step after the start has ended, the table is not in place and no error is
    // known (with Try again).
    'reach_not_in_place',
    // 8 Dec 2026: the VPN's forward filter on a server that already ran the
    // VPN - an owner's configuration or table left alone, or a step that did
    // not finish; since its fix round also the line the owner removed, rules
    // no longer loaded and a step that could not run (their words: the
    // screen part vpnFilterLines).
    'vpn_forward_owner_changed', 'vpn_forward_failed', 'vpn_forward_removed', 'vpn_forward_unloaded', 'vpn_forward_unknown',
    // 10 Dec 2026: site units without the address block after the step after the start (worded
    // by reason: kept as the owner changed them, not changed now, the step not run, not yet read).
    'site_address_block',
    // 19 Dec 2026: Postfix cannot deliver mail to this server's mailboxes because of its limits on one
    // mailbox file (its words: the screen part componentInstall); the line opens the Postfix page.
    'mail_delivery_blocked',
    // 23 Dec 2026: mail does not pass an antivirus (its words: the screen part mailVirus).
    'mail_virus_scan',
    // 23 Dec 2026: copies of the mail that do not reach their remote place (its words: the screen
    // part mailRemoteLines, one body per group of reasons); the line opens Mail backups.
    'mail_remote',
    // R4b: site units not given the protection that hides other customers' processes and accounts, or one restarted with it
    // that does not run (worded by group: start_failed, waits, failed, owner, older, mount_table, unknown).
    'site_view',
];
// R4a: the administrator's Try again of the reach table's lines and the Turn
// on again of its "off" lines; the panel answers when the step has run (up to
// a few minutes).
const REACH_URL = '/api/v1/metrics/reach';
// The owner's "off": its one press is Turn on again, never Try again.
const REACH_OFF: readonly string[] = ['reach_turned_off', 'reach_off_loaded'];
// Why a program start was refused (reach_start_refused); another reason has no words here.
const REACH_REFUSED: readonly string[] = ['set', 'record', 'kept_file', 'port_held', 'stopped'];
// Lines that only tell: nothing for a press to do.
const REACH_TELL: readonly string[] = ['reach_owner_entry_unused', 'reach_seen', 'reach_seen_more', 'reach_seen_scan', 'reach_syncookies_always', 'reach_wide_listen', 'reach_low_port_start', 'reach_seen_full', 'reach_local_range_low'];
// What a refused port is (the agent names it from the panel's records, never the site; second boundary
// review, B-1). No line carries anything to copy (fourth fix round, N3).
// 'unproven' (third fix round, N-S2): the panel's own kind for a dropped answer of a site whose programs'
// ports wait for its account's proof. 'closed_never' (round 5c): a closed port nothing in the owner's file opens
// (the agent and the panel class it from the one Go source; this screen keeps no list of ports).
// 'closed_cache' (fix round 9, lab W1): the panel's own kind of a closed port that is the shared cache.
const REACH_PORT_KINDS: readonly string[] = ['closed', 'closed_cache', 'closed_never', 'site', 'service', 'account', 'nothing', 'unproven'];
const isPort = (n: unknown): n is number => Number.isInteger(n) && (n as number) > 0 && (n as number) < 65536;
const isPorts = (v: unknown): v is number[] => Array.isArray(v) && v.every(isPort);
// The VPN's filter: the parts an owner's change is about and the steps a
// failure can name; anything else reads as "unknown", never as fine.
// R7 second fix round: the groups of the repair of the sites' own account files.
const ACCOUNT_FILES = ['server_files_put_right', 'server_files_covered', 'repair_failed'];
const VPN_FORWARD_PARTS = ['config', 'table'];
const VPN_FORWARD_REASONS = ['read', 'interface', 'table', 'apply', 'verify', 'write', 'record'];

/** The VPN's filter lines' {other} and {detail} (fix round, 10 Dec 2026). */
export function vpnForwardVars(problem: { kind: string; name?: string; reason?: string }, t: ReturnType<typeof useI18n>['t']): { other: string; detail: string } {
    const part = problem.reason ?? '';
    const other = problem.kind === 'vpn_forward_failed'
        ? t(`pnow.vpn_forward.reason.${VPN_FORWARD_REASONS.includes(part) ? part : 'unknown'}` as TranslationKey)
        : t(`pnow.vpn_forward.part.${VPN_FORWARD_PARTS.includes(part) ? part : 'unknown'}` as TranslationKey);
    return { other, detail: problem.name ? t('pnow.vpn_forward.detail', { detail: problem.name }) : '' };
}
// Slice B1: the administrator's Try again and Open the port of those lines.
const DBTOOLS_PORT_URL = '/api/v1/metrics/dbtools-port';
// alpha.149: Apply again for those users; the panel runs it apart from the page.
const DB_LIMITS_URL = '/api/v1/metrics/database-limits/apply';
// The outcomes the panel tells apart (review of PR #370, finding 7).
const DB_LIMITS_STATES = ['agent', 'prerequisite', 'connection', 'refused', 'failed', 'unknown'];
// The reason codes a line words (finding 15); the journal holds the detail.
const DB_LIMITS_REASONS = ['agent_unreachable', 'server_not_running', 'connection_refused', 'refused_privileged', 'refused_member', 'refused_not_recorded',
    'refused_absent', 'engine_refused', 'result_unknown', 'not_known_yet', 'server_record_unreadable', 'record_unreadable'];

/** The database limits line's title, body and reason (their own words, ../i18n/dbLimits.ts). */
export function dbLimitsLine(problem: { name?: string; reason?: string; value: number; subject?: string }, say: DbLimitsSay): { title: string; body: string; why: string } {
    const state = DB_LIMITS_STATES.includes(problem.name ?? '') ? problem.name : 'failed';
    const reason = DB_LIMITS_REASONS.includes(problem.reason ?? '') ? problem.reason : '';
    return {
        title: problem.reason === 'record_unreadable' ? say('pnow.database_limits_unapplied.title_record')
            : say('pnow.database_limits_unapplied.title', { value: problem.value, domain: problem.subject ?? '' }),
        body: say(`pnow.database_limits_unapplied.${state}` as DbLimitsWordKey),
        why: reason ? say('pnow.database_limits_unapplied.why', { reason: say(`pnow.database_limits_unapplied.reason.${reason}` as DbLimitsWordKey) }) : '',
    };
}
// The doors the administrator may close again after the server owner undid them.
// The action of a site's default memory limit fixed for the server's earlier memory (S4 R2a).
const SITE_MEMORY_DEFAULT_URL = '/api/v1/rights/site-memory-default';
const RECLOSE = ['at', 'stock_pool', 'cron', 'linger', 'dbtools_server'];
const SOURCES = ['services', 'metrics', 'disk', 'certificates', 'mail_queue', 'mail_policy', 'mail_virus', 'security_updates', 'sites', 'names', 'database_roles', 'mail_remote'] as const;

/** The words of a problem's title and body; alerts use the same (alpha.127). */
export function problemVars(
    problem: { kind: string; subject?: string; name?: string; value: number; detail?: string; port?: number; holder?: string; ports?: number[]; reason?: string },
    t: ReturnType<typeof useI18n>['t'],
): Record<string, string | number> {
    const vars: Record<string, string | number> = {
        name: componentName({ id: problem.subject ?? '', name: problem.name }, t),
        domain: problem.subject ?? '',
        other: problem.name ?? '',
        detail: problem.detail ?? '',
        port: problem.port ?? '',
        holder: problem.holder ?? '',
        list: (problem.ports ?? []).join(', '),
        days: Math.max(problem.value, 0),
        value: problem.kind === 'disk_full' || problem.kind.endsWith('_sustained') ? t('monitoring.pct', { n: Math.round(problem.value) }) : problem.value,
    };
    // alpha.149 (lab O3): a change of limits that did not reach every site names
    // its reason by code, in the page's words; a reason this page has no words for
    // (an earlier release's text) is the general sentence pointing to the journal.
    // Fix round (F9): each site by its own reason.
    if (problem.kind === 'site_limits_unapplied') Object.assign(vars, unappliedVars(problem, t as (key: string, values?: Record<string, string | number>) => string));
    // R3a fifth fix round (SF-b): the drop-in line's name is what failed, a line break, then the files.
    if (problem.kind === 'site_php_owner_file') {
        const [reason, files] = (problem.name ?? '').includes('\n') ? (problem.name ?? '').split('\n', 2) : ['', problem.name ?? ''];
        vars.other = files;
        vars.why = reason ? ` ${t('php.limitsWhy', { reason })}` : '';
    }
    // The VPN's filter (fix round, 10 Dec 2026): {other} is a plain clause in
    // the reader's language; the command or the agent's own words follow as
    // the administrator's technical detail, marked as such.
    if (problem.kind.startsWith('vpn_forward_')) Object.assign(vars, vpnForwardVars(problem, t));
    return vars;
}

// 21 Nov 2026: mail signing is worded per state, each with its concrete step
// (cmd/panel/mail_signing_problem.go); a state this screen does not know reads
// as "unknown", never as fine.
// 22 Nov 2026 (B4): a main.cf filter list CelikPanel cannot read entry by
// entry has two states of its own, never the hand-changed port-25 words.
// 16 Dec 2026 (bag 1): a kept opendkim.conf that does not listen where Postfix
// hands mail over has its own state and title: mail leaves unsigned.
const MAIL_SIGNING_STATES = ['conf_kept', 'conf_kept_unsigned', 'port25_kept', 'port25_variable', 'port25_variable_own', 'submit_open', 'unsupported', 'failed', 'unknown'];

/** The catalogue key of a problem's body. */
export function problemBodyKey(problem: { kind: string; name?: string; subject?: string; value?: number; reason?: string; way?: string }): TranslationKey {
    if (problem.kind === 'mail_signing') {
        return `pnow.mail_signing.${MAIL_SIGNING_STATES.includes(problem.name ?? '') ? problem.name : 'unknown'}` as TranslationKey;
    }
    // 22 Nov 2026 (B3): worded per step; an unknown step reads as the Agent's failure.
    if (problem.kind === 'mail_autoresponder_foreign') {
        const step = ['agent_unreachable', 'agent_build', 'agent_failed'].includes(problem.subject ?? '') ? problem.subject : 'agent_failed';
        return `pnow.mail_autoresponder_foreign.${step}` as TranslationKey;
    }
    // alpha.144 (alpha.143 lab): one database is said in the singular.
    if ((problem.kind === 'postgresql_databases_open' || problem.kind === 'postgresql_databases_unreadable') && problem.value === 1) {
        return `pnow.${problem.kind}.body_one` as TranslationKey;
    }
    // alpha.144: nginx's test named no file.
    // alpha.145 (security): no address: webmail's local server.
    if (problem.kind === 'webmail_address_refused' && !problem.subject) return (problem.name ? 'pnow.webmail_local_server.refused' : 'pnow.webmail_local_server.refused_unnamed') as TranslationKey;
    if (problem.kind === 'webmail_address_kept' && !problem.subject) return ((problem.name ?? '').endsWith('.celikpanel-pending') ? 'pnow.webmail_local_server.kept' : 'pnow.webmail_local_server.kept_no_text') as TranslationKey;
    if (problem.kind === 'webmail_address_refused' && !problem.name) return 'pnow.webmail_address_refused.body_unnamed' as TranslationKey;
    // 20 Dec 2026: the panel giving webmail its address, worded by what it waits for
    // (screen part webmailAuto); a reason without words of its own is said generally.
    if (problem.kind === 'webmail_address_waiting') {
        const worded = ['no_name', 'dns_unknown', 'server_address_unknown', 'record_needed', 'record_needed_peer', 'record_needed_zone', 'points_elsewhere', 'firewall_closed', 'zone_not_seen', 'zone_has_record', 'certificate_refused', 'limit_today', 'record_refused', 'refused', 'web_server'];
        return (worded.includes(problem.reason ?? '') ? `pnow.webmail_address_waiting.body_${problem.reason}` : 'pnow.webmail_address_waiting.body') as TranslationKey;
    }
    // The VPN's filter (fix round, 10 Dec 2026): the configuration's
    // permissions and a VPN that was restarting have words of their own;
    // without the line to add, the words do not offer one.
    if (problem.kind === 'vpn_forward_owner_changed' && problem.reason === 'permissions') return 'pnow.vpn_forward_owner_changed.body_permissions';
    // VPN filter, second fix round: the owner's live change and the agent's unreadable record need no line to add.
    if (problem.kind === 'vpn_forward_owner_changed' && problem.reason === 'live') return 'pnow.vpn_forward_owner_changed.body_live';
    if (problem.kind === 'vpn_forward_unknown' && problem.reason === 'record') return 'pnow.vpn_forward_unknown.body_record';
    if (problem.kind === 'vpn_forward_failed' && problem.reason === 'restarting') return 'pnow.vpn_forward_failed.body_restarting';
    // alpha.165: the VPN's rules not loaded, worded by the VPN rules guard's state of the latest read
    // (screen part vpnGuardLines); none, or a state this screen does not know, makes no claim about a guard.
    if (problem.kind === 'vpn_forward_unloaded' && ['on', 'could_not', 'left', 'not_placed', 'placing', 'off', 'removed', 'changed', 'record_lost'].some((state) => problem.name === `guard_${state}`)) return `pnow.vpn_forward_unloaded.body_${problem.name}` as TranslationKey;
    if (['vpn_forward_owner_changed', 'vpn_forward_failed', 'vpn_forward_unknown'].includes(problem.kind) && !problem.subject) return `pnow.${problem.kind}.body_noline` as TranslationKey;
    // CelikPanel's text is named only when it lies beside the owner's file.
    if (problem.kind === 'webmail_address_kept' && !(problem.name ?? '').endsWith('.celikpanel-pending')) return 'pnow.webmail_address_kept.body_no_text' as TranslationKey;
    // alpha.145 (review of PR #357, finding 2): CelikPanel's own earlier text
    // that it could not rewrite: the journal and a restart, never a hand edit.
    if (problem.kind === 'webmail_cannot_send' && problem.subject === 'rewrite_failed') return 'pnow.webmail_cannot_send.body_rewrite_failed' as TranslationKey;
    // alpha.145: CelikPanel's text is named only when it lies beside the configuration.
    if (problem.kind === 'webmail_cannot_send' && !(problem.name ?? '').endsWith('.celikpanel-pending')) return 'pnow.webmail_cannot_send.body_no_text' as TranslationKey;
    // R3-0 fix round: a newer release's unfinished move of a site's PHP, which this release neither finishes nor undoes.
    if (problem.kind === 'site_move_kept' && problem.reason === 'later_release') return 'pnow.site_move_kept.body_later_release' as TranslationKey;
    // alpha.149 (lab D6): a program put back with its earlier file that does not run is named.
    if (problem.kind === 'site_move_kept' && problem.name) return 'pnow.site_move_kept.body_stopped' as TranslationKey;
    // alpha.150: a kept record of a site's scheduled tasks says how they run now, when the agent knows it.
    if (problem.kind === 'site_move_kept' && ['tasks_none', 'tasks_timers', 'tasks_cron'].includes(problem.reason ?? '')) return `pnow.site_move_kept.body_${problem.reason}` as TranslationKey;
    // alpha.149 (lab O3; fix round F9): each site by its own reason; "not known" never "earlier limits"; one site in the singular.
    if (problem.kind === 'site_limits_unapplied') return unappliedKey(problem, 'body') as TranslationKey;
    // alpha.150 fix round G2: a site outside again; the sites that could not be read, by why.
    if (problem.kind === 'site_auto_move_failed' && problem.name === 'outside') return 'pnow.site_auto_move_failed.body_outside' as TranslationKey;
    if (problem.kind === 'site_auto_move_unread' && problem.reason === 'sites') return 'pnow.site_auto_move_unread.body_sites' as TranslationKey;
    // Second review (N3): the panel's own record of the moves cannot be read.
    if (problem.kind === 'site_auto_move_unread' && problem.reason === 'record') return 'pnow.site_auto_move_unread.body_record' as TranslationKey;
    // Slice B1 fix round (point 4): 1924 not let in, and the panel did not open it by itself.
    // R3a part 6: the site is down because its own PHP service is not running (its own line names the service).
    if (problem.kind === 'site_down' && problem.reason === 'own_php_stopped') return 'pnow.site_down.body_own_php' as TranslationKey;
    if (problem.kind === 'dbtools_firewall' && problem.reason === 'not_opened') return 'pnow.dbtools_firewall.body_not_opened' as TranslationKey;
    // Second fix round (point 4b): the panel could not record an opening, so it did not open 1924 by itself.
    if (problem.kind === 'dbtools_firewall' && problem.reason === 'not_recorded') return 'pnow.dbtools_firewall.body_not_recorded' as TranslationKey;
    // R4a fix round: the owner removed the unit's file; a refused program start by its reason.
    // The two "off" kinds (REACH_OFF) spelled out: this function stands on its own (tests evaluate it).
    if ((problem.kind === 'reach_turned_off' || problem.kind === 'reach_off_loaded') && problem.name === 'unit_removed') return `pnow.${problem.kind}.body_removed` as TranslationKey;
    // Third fix round (N-M8): the guard's timer is not on, so no reload is promised.
    if (problem.kind === 'reach_missing' && problem.name === 'guard_off') return 'pnow.reach_missing.body_noguard' as TranslationKey;
    // Fix round 9 (lab D5): loaded, but the panel has no record of it (subject: why, when known).
    if (problem.kind === 'reach_not_installed' && problem.name === 'loaded') return (problem.subject ? 'pnow.reach_not_installed.body_loaded_why' : 'pnow.reach_not_installed.body_loaded') as TranslationKey;
    // Third fix round (N-M6): a masked unit or timer (subject names them).
    if ((problem.kind === 'reach_turned_off' || problem.kind === 'reach_off_loaded') && problem.name === 'masked') return `pnow.${problem.kind}.body_masked` as TranslationKey;
    if (problem.kind === 'reach_start_refused') return `pnow.reach_start_refused.body_${problem.reason}` as TranslationKey;
    // R3a third fix round (S4): the line names the owner's drop-ins of a site's own PHP service
    // (fourth fix round: the drop-in files, .conf; an earlier build's Agent named the folder, .service.d).
    if (problem.kind === 'site_php_owner_file' && /\.(service\.d|conf)$/.test(problem.name ?? '')) return 'pnow.site_php_owner_file.body_drop_in' as TranslationKey;
    // R4a review S1: a site whose account is a PostgreSQL role is one of three kinds (the line's
    // reason): CelikPanel's own database account and a role CelikPanel has no record of have words
    // of their own; another customer's user keeps the first words. (Each key function stays
    // self-contained: tests evaluate them alone.)
    if (problem.kind === 'postgresql_role_account' && (problem.reason === 'engine' || problem.reason === 'unrecorded')) return `pnow.postgresql_role_account.body_${problem.reason}` as TranslationKey;
    // 10 Dec 2026: the address block's line by its reason code (11 Dec 2026: one code per line, each
    // with its own actor and action); a code this page does not know reads as not brought to its
    // form now, with the detail in the Agent's journal - never as a verified failure (fix round 2).
    if (problem.kind === 'site_address_block') {
        const known = ['owner_changed', 'reload', 'reload_off', 'busy', 'in_move', 'move_running', 'update_running', 'update_unknown',
            'write_failed', 'read_failed', 'unexpected_form', 'folder_unreadable', 'journal_unreadable', 'older', 'no_header', 'off_waits', 'off_failed',
            'still_carries', 'not_read_now', 'older_off', 'unknown', 'unknown_run'];
        const reason = known.includes(problem.reason ?? '') ? problem.reason : (problem.subject ? 'unknown' : 'unknown_run');
        // A reason of the whole check names no unit: its sentence has no name after a colon.
        return `pnow.site_address_block.body_${reason === 'busy' && !problem.subject ? 'busy_run' : reason}` as TranslationKey;
    }
    // R4b: the site view's line by its group; a group this page does not know reads as not given now.
    if (problem.kind === 'site_view') {
        const known = ['start_failed', 'waits', 'failed', 'owner', 'older', 'mount_table', ...ACCOUNT_FILES, 'unknown'];
        const group = known.includes(problem.reason ?? '') ? problem.reason ?? '' : 'unknown';
        return `pnow.site_view.body_${group}${!problem.subject && ['waits', 'failed', 'unknown'].includes(group) ? '_run' : ''}` as TranslationKey;
    }
    // 19 Dec 2026: a value Postfix refuses as a number is the server owner's to correct.
    if (problem.kind === 'mail_virus_scan') return `pnow.mail_virus_scan.body_${problem.name}` as TranslationKey;
    if (problem.kind === 'mail_delivery_blocked' && problem.reason === 'mailbox_file_limit_invalid') return 'pnow.mail_delivery_blocked.body_invalid' as TranslationKey;
    // 23 Dec 2026: the remote copies of the mail by what has to be done; a reason this page does not
    // know is the general sentence, which points to the page that has the reason.
    if (problem.kind === 'mail_remote') {
        const reason = problem.reason ?? '';
        // The newest copies are there; what does not work is clearing the older ones.
        if (problem.way === 'kept' && !['remote_foreign_copies', 'remote_not_newest'].includes(reason)) return 'pnow.mail_remote.body_kept' as TranslationKey;
        const group = ['engine_missing', 'engine_unsupported', 'engine_no_package', 'engine_install_failed', 'engine_box'].includes(reason) ? 'program'
            : reason.startsWith('REMOTE_') || reason === 'DESTINATION_NOT_AVAILABLE' || reason === 'remote_store_locked' ? 'place'
            : reason === 'remote_passphrase' ? 'passphrase'
            : ['remote_store_missing', 'remote_store_other', 'remote_store_empty', 'remote_store_damaged', 'remote_other_mailbox', 'remote_store_too_large'].includes(reason) ? 'store'
            : reason === 'remote_foreign_copies' ? 'foreign' : reason === 'remote_not_newest' ? 'ahead'
            : reason === 'remote_no_new_night' ? 'night'
            : ['remote_waiting', 'remote_unchecked', 'remote_time_limit', 'remote_interrupted', 'remote_stopped'].includes(reason) ? 'slow' : '';
        return (group ? `pnow.mail_remote.body_${group}` : 'pnow.mail_remote.body') as TranslationKey;
    }
    return `pnow.${problem.kind}.body` as TranslationKey;
}

/** The catalogue key of a problem's link: a site whose account is CelikPanel's own or an unrecorded role opens the site (R4a review S1). */
export function problemActionKey(problem: { kind: string; name?: string; reason?: string }): TranslationKey {
    if (problem.kind === 'postgresql_role_account' && (problem.reason === 'engine' || problem.reason === 'unrecorded')) return 'pnow.postgresql_role_account.action_domains' as TranslationKey;
    return `pnow.${problem.kind}.action` as TranslationKey;
}

/** The catalogue key of a problem's title (22 Nov 2026: one signing state signs nothing). */
export function problemTitleKey(problem: { kind: string; name?: string; subject?: string; value?: number; reason?: string; way?: string }): TranslationKey {
    // The mail does arrive there; only older copies are not cleared.
    if (problem.kind === 'mail_remote' && (problem.way === 'kept' || ['remote_foreign_copies', 'remote_not_newest'].includes(problem.reason ?? ''))) return 'pnow.mail_remote.title_kept' as TranslationKey;
    if (problem.kind === 'reach_seen' && problem.way === 'dropped') return 'pnow.reach_seen.title_dropped' as TranslationKey;
    if (problem.kind === 'reach_seen' && problem.reason === 'unlisted') return 'pnow.reach_seen.title_unlisted' as TranslationKey;
    // R4a review S1: the kind is the line's reason; an alert carries none, and CelikPanel's own
    // database account is known there by its name (only the critical kinds become alerts).
    if (problem.kind === 'postgresql_role_account' && (problem.reason === 'engine' || problem.reason === 'unrecorded')) return `pnow.postgresql_role_account.title_${problem.reason}` as TranslationKey;
    if (problem.kind === 'postgresql_role_account' && !problem.reason && problem.name === 'celikpanel_admin') return 'pnow.postgresql_role_account.title_engine' as TranslationKey;
    // alpha.145 (security): no address: webmail's local server.
    if ((problem.kind === 'webmail_address_kept' || problem.kind === 'webmail_address_refused') && !problem.subject) return 'pnow.webmail_local_server.title' as TranslationKey;
    if (problem.kind === 'webmail_address_waiting' && !problem.subject) return 'pnow.webmail_address_waiting.title_none' as TranslationKey;
    if (problem.kind === 'mail_signing' && problem.name === 'port25_variable_own') return 'pnow.mail_signing.port25_variable_own_title' as TranslationKey;
    if (problem.kind === 'mail_signing' && problem.name === 'conf_kept_unsigned') return 'pnow.mail_signing.conf_kept_unsigned_title' as TranslationKey;
    if (problem.kind === 'vpn_forward_owner_changed' && problem.reason === 'live') return 'pnow.vpn_forward_owner_changed.title_live' as TranslationKey;
    // alpha.149 (lab O3; fix round F9).
    if (problem.kind === 'site_limits_unapplied') return unappliedKey(problem, 'title') as TranslationKey;
    if (problem.kind === 'site_auto_move_unread' && problem.name === 'record') return 'pnow.site_auto_move_unread.title_record' as TranslationKey;
    if (problem.kind === 'reach_start_refused' && problem.reason === 'stopped') return 'pnow.reach_start_refused.title_stopped' as TranslationKey;
    if (problem.kind === 'reach_not_installed' && problem.name === 'loaded') return 'pnow.reach_not_installed.title_loaded' as TranslationKey;
    // Lab of 17 Dec 2026: a line whose reason is that CelikPanel did not look at the site programs
    // (the panel's update, a move or an operation was running, systemd could not be asked, the folder
    // or a move's record could not be read) says so; only a verified lack keeps "lack" in its title.
    // Before it, Problems now said "lack the block" for minutes after every panel update.
    if (problem.kind === 'site_address_block' && ['busy', 'in_move', 'move_running', 'update_running', 'update_unknown',
        'not_read_now', 'folder_unreadable', 'journal_unreadable'].includes(problem.reason ?? '')) return 'pnow.site_address_block.title_not_checked' as TranslationKey;
    // 11 Dec 2026: where the block is not written on this server, the lines name units whose line
    // could not be taken out yet.
    if (problem.kind === 'site_address_block' && problem.name === 'off') return 'pnow.site_address_block.title_off' as TranslationKey;
    if (problem.kind === 'site_view' && problem.reason === 'start_failed') return 'pnow.site_view.title_start_failed' as TranslationKey;
    // The same for the site view's waits group (its units were not looked at now).
    if (problem.kind === 'site_view' && problem.reason === 'waits') return 'pnow.site_view.title_waits' as TranslationKey;
    // R4c: a root below which sites' folders are bound is not a mount point of its own, or binds stay hidden below it.
    if (problem.kind === 'site_view' && problem.reason === 'mount_table') return 'pnow.site_view.title_mount_table' as TranslationKey;
    // beta.3 check (19 Dec 2026, U4-1): a unit changed by hand is not read for what it carries, so its title says only that.
    if (problem.kind === 'site_view' && problem.reason === 'owner') return 'pnow.site_view.title_owner' as TranslationKey;
    // R7 second fix round: the account files' repair (an alert carries the group as its name).
    const group = problem.reason ?? problem.name ?? '';
    if (problem.kind === 'site_view' && ACCOUNT_FILES.includes(group)) return `pnow.site_view.title_${group}` as TranslationKey;
    // alpha.144 (alpha.143 lab): "1 PostgreSQL databases" was one database.
    if ((problem.kind === 'postgresql_databases_open' || problem.kind === 'postgresql_databases_unreadable') && problem.value === 1) {
        return `pnow.${problem.kind}.title_one` as TranslationKey;
    }
    return `pnow.${problem.kind}.title` as TranslationKey;
}

/**
 * Fix round 9 (lab W4): an alert keeps the line's key, not its port; a reach_seen alert's port and
 * way are read from its key ("reach_seen:<account>:<way>:<port>"), so its title names the port.
 */
export function alertProblem<T extends { kind: string; key?: string }>(alert: T): T & { port?: number; way?: string } {
    const parts = alert.kind === 'reach_seen' ? /^reach_seen:[^:]+:(refused|dropped):(\d{1,5})$/.exec(alert.key ?? '') : null;
    return parts ? { ...alert, way: parts[1], port: Number(parts[2]) } : alert;
}

/** Whether a kind is one this screen has words for. */
export function isProblemKind(kind: unknown): kind is ProblemKind {
    return typeof kind === 'string' && (KINDS as readonly string[]).includes(kind);
}
const REASONS = ['checking', 'unreadable', 'not_scanned', 'stale'] as const;

export interface Problem {
    key: string;
    kind: ProblemKind;
    severity: 'warning' | 'critical';
    actor: string;
    subject?: string;
    name?: string;
    unit?: string;
    value: number;
    since?: string;
    observed_at?: string;
    action: { kind: 'start_service' | 'open' | 'reclose' | 'apply_default' | 'apply_db_limits' | 'retry_move' | 'retry_dbtools_port' | 'open_dbtools_port' | 'retry_reach' | 'turn_on_reach' | 'none'; to?: string };
    /** R4a fix round (reach_start_refused): the agent's own words for the refusal. */
    detail?: string;
    /**
     * R4a (reach_seen, one line per site and port; second boundary review, B-1): the port, the way (refused: its code
     * tried to reach it; dropped: its program answered on it), what the port is (reason), the site whose program it
     * is (holder); value is the account's number. Nothing is offered to copy (fourth fix round, N3).
     * reach_seen_scan: ports are the first ten of value different ports.
     */
    port?: number;
    way?: string;
    holder?: string;
    ports?: number[];
    /** alpha.150 (site_auto_move_failed): the site's domain, for its Try again. */
    domain_id?: number;
    /** alpha.150 fix round G5 (site_auto_move_failed): which part ended the move, and whether it put the site back. */
    part?: string;
    put_back?: boolean;
    /** alpha.149 (database_limits_unapplied): the stored reason as a code. */
    reason?: string;
    /** alpha.135 (disk_full): what deletions left, which can be deleted now. */
    holding_count?: number;
    holding_bytes?: number;
}

export interface ProblemsReport {
    checked_at: string;
    problems: Problem[];
    unknown: { source: (typeof SOURCES)[number]; reason: (typeof REASONS)[number] }[];
    /** alpha.150 (D-048): the panel moving sites into their limits by itself (one calm line, nobody acts). */
    site_move_progress?: { done: number; total: number; waiting?: string };
}

function decodeMoveProgress(raw: unknown): ProblemsReport['site_move_progress'] {
    const p = raw as { done?: unknown; total?: unknown; waiting?: unknown } | null;
    return p && typeof p === 'object' && typeof p.done === 'number' && typeof p.total === 'number' && p.total > 0
        ? { done: p.done, total: p.total, waiting: typeof p.waiting === 'string' ? p.waiting : undefined } : undefined;
}

// A problem of a kind this screen has no words for is left out rather than
// shown without its reason; an answer of another shape is not a list.
export function decodeProblems(raw: unknown): ProblemsReport {
    const body = raw as Partial<ProblemsReport> | null;
    if (!body || typeof body !== 'object' || !Array.isArray(body.problems) || !Array.isArray(body.unknown)) throw new Error('shape');
    const problems = body.problems.filter((p): p is Problem => (
        !!p && typeof p === 'object' && KINDS.includes(p.kind) && typeof p.key === 'string'
        && (p.kind !== 'reach_start_refused' || REACH_REFUSED.includes(p.reason ?? ''))
        && (p.severity === 'warning' || p.severity === 'critical') && typeof p.value === 'number'
        && !!p.action && (p.action.kind === 'open' ? typeof p.action.to === 'string' && p.action.to.startsWith('/')
            : p.action.kind === 'retry_move' ? p.kind === 'site_auto_move_failed' && typeof p.domain_id === 'number' && p.domain_id > 0
            : p.action.kind === 'retry_dbtools_port' ? p.kind === 'dbtools_port_other' || p.kind === 'dbtools_port_unchecked'
            : p.action.kind === 'open_dbtools_port' ? p.kind === 'dbtools_firewall'
            : p.action.kind === 'retry_reach' ? p.kind.startsWith('reach_') && !REACH_OFF.includes(p.kind)
                && (p.kind !== 'reach_start_refused' || REACH_REFUSED.includes(p.reason ?? ''))
            : p.action.kind === 'turn_on_reach' ? REACH_OFF.includes(p.kind)
            : p.action.kind === 'none' ? REACH_TELL.includes(p.kind)
                && (p.kind !== 'reach_seen' || (p.value > 0 && isPort(p.port) && (p.way === 'refused' || p.way === 'dropped') && REACH_PORT_KINDS.includes(p.reason ?? ''))
                    // Fifth fix round (S-5): refused while the list was full - no port.
                    || (p.value > 0 && p.reason === 'unlisted' && p.way === 'refused' && !p.port))
                && (p.kind !== 'reach_seen_full' || (Number.isInteger(p.value) && p.value > 0 && /^[0-9]{1,6}$/.test(p.name ?? '') && !!p.subject))
                && (p.kind !== 'reach_local_range_low' || (isPort(p.value) && isPorts(p.ports) && (p.ports ?? []).length > 0 && isPort(Number(p.name)) && /^[0-9]+$/.test(p.name ?? '')))
                && (p.kind !== 'reach_seen_scan' || (p.value > 0 && isPorts(p.ports)))
                && (p.kind !== 'reach_wide_listen' || (p.value > 0 && isPorts(p.ports)))
                && (p.kind !== 'reach_low_port_start' || (Number.isInteger(p.value) && p.value >= 0 && p.value < 1024))
            : p.action.kind === 'reclose' ? RECLOSE.includes(p.action.to ?? '') : p.action.kind === 'apply_default' ? p.kind === 'site_memory_default'
                : p.action.kind === 'apply_db_limits' ? p.kind === 'database_limits_unapplied'
                    : p.action.kind === 'start_service' && typeof p.unit === 'string')
    ));
    const unknown = body.unknown.filter((u): u is ProblemsReport['unknown'][number] => (
        !!u && SOURCES.includes(u.source) && REASONS.includes(u.reason)
    ));
    return { checked_at: typeof body.checked_at === 'string' ? body.checked_at : '', problems, unknown, site_move_progress: decodeMoveProgress(body.site_move_progress) };
}

// R4a (review L-B2 (b); second boundary review, B-1; fourth fix round, N3):
// one port a site's code was refused, or its program answered on, in the
// last 24 hours, with what the port is - port 25 is the site owner's (587
// signed in). Nothing is offered to copy and no command is built from what
// the table saw: for a port that is not closed on purpose the line says in
// words that the server's owner adds an entry for the site's account number
// to the owner's file. The line leaves by itself.
function ReachSeenBody({ problem, t }: { problem: Problem; t: (key: TranslationKey, vars?: Record<string, string | number>) => string }) {
    const account = problem.value;
    const port = problem.port as number;
    const file = problem.name || '/etc/celikpanel-reach/allow.nft';
    const dropped = problem.way === 'dropped';
    const vars = { port, holder: problem.holder ?? '', file, account };
    const ownersEntry = problem.reason !== 'closed' && problem.reason !== 'closed_cache' && problem.reason !== 'closed_never' && problem.reason !== 'unproven';
    // Fix round 9 (lab W1, W2): Redis and Memcached have the cache's sentence (the panel names them
    // 'closed_cache'), not SSH's; the sentence about a program's answers leaving is said only on such a line.
    const kindKey = `pnow.reach_seen.kind_${problem.reason}`;
    // Fifth fix round (S-5): refused while the list of refused attempts was full - no port is known.
    if (problem.reason === 'unlisted') {
        return (
            <div className="mt-1 space-y-2 text-sm leading-6 text-fg-muted" data-problem-reach-seen={account} data-reach-seen-kind="unlisted">
                <p>{t('pnow.reach_seen.unlisted')}</p>
                <p className="text-xs text-fg-subtle">{t('pnow.reach_seen.leaves_unlisted')}</p>
            </div>
        );
    }
    return (
        <div className="mt-1 space-y-2 text-sm leading-6 text-fg-muted" data-problem-reach-seen={account} data-reach-seen-port={port}>
            {!dropped && port === 25 ? <p data-reach-seen-mail="">{t('pnow.reach_seen.mail')}</p> : (
                <p data-reach-seen-kind={problem.reason}>
                    {t(dropped ? 'pnow.reach_seen.dropped' : 'pnow.reach_seen.refused', vars)} {t(kindKey as TranslationKey, vars)}
                </p>
            )}
            {ownersEntry && <p data-reach-seen-owner="">{t(dropped ? 'pnow.reach_seen.owner_listen' : 'pnow.reach_seen.owner_reach', vars)}</p>}
            <p className="text-xs text-fg-subtle">{t(dropped ? 'pnow.reach_seen.leaves_dropped' : 'pnow.reach_seen.leaves')}</p>
        </div>
    );
}

export function ProblemsNow({
    omit = [],
    here,
    quiet = false,
}: {
    /** Kinds another card on the same screen already shows. */
    omit?: readonly ProblemKind[];
    /** The screen this list is on: a link to it is not drawn. */
    here?: string;
    /** Dashboard: nothing while reading, when clear or when the list cannot be read. */
    quiet?: boolean;
}) {
    const { t: screenT, locale } = useI18n();
    // alpha.149: the site limits lane's words (route-scoped) before the screen catalogue.
    const t = withSiteLimitsLane(locale, screenT);
    const handle = useRemote(PROBLEMS_URL, decodeProblems);
    const reread = handle.retry;
    useEffect(() => {
        // alpha.125 rule: no read while the tab is hidden; one at once when
        // shown again, never two at once. Reads only.
        // Gizli sekmede okuma yok; görününce bir kez okur. Yalnız okur.
        return startVisibleReads(reread, REFRESH_MS, { setInterval: (callback, ms) => setInterval(callback, ms) as unknown as number, clearInterval: (id) => clearInterval(id) });
    }, [reread]);
    useInvalidation(['components', 'domains'], () => void handle.retry());
    const [starting, setStarting] = useState<string | null>(null);
    const [outcome, setOutcome] = useState<ApiError | null>(null);
    const [failed, setFailed] = useState<{ key: string; text: string } | null>(null);
    // The last close-again's result when it did not close the door (failed,
    // or cut by a panel restart): read once when a line offers it (reads only).
    const [lastReclose, setLastReclose] = useState<RecloseStatus | null>(null);
    const listed = handle.remote.state === 'known' ? handle.remote.value : handle.remote.state === 'unknown' ? handle.remote.previous?.value : undefined;
    const offersReclose = (listed?.problems ?? []).some((p: Problem) => p.action.kind === 'reclose');
    // alpha.149 (finding 18): the database limits' words come with such a line.
    const dbWords = useDbLimitsWords((listed?.problems ?? []).some((p: Problem) => p.kind === 'database_limits_unapplied'));
    const readLastReclose = useCallback(async () => {
        const read = await readRemote(RECLOSE_URL, (raw) => raw as RecloseStatus);
        if (read.state === 'known') setLastReclose(read.value);
    }, []);
    useEffect(() => {
        if (offersReclose) void readLastReclose();
    }, [offersReclose, readLastReclose]);

    const clock = (iso?: string) => {
        if (!iso) return '';
        const at = new Date(iso);
        if (Number.isNaN(at.getTime())) return '';
        const sameDay = at.toDateString() === new Date().toDateString();
        return at.toLocaleString(locale, sameDay ? { hour: '2-digit', minute: '2-digit' } : { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
    };

    // Start, as on the component's own page: one request, a known outcome
    // stays on screen, an unknown one is said and the state is read again.
    // Nothing is sent twice: the button is busy until the answer is in.
    const start = async (problem: Problem) => {
        const name = componentName({ id: problem.subject ?? problem.unit ?? '', name: problem.name }, t);
        setOutcome(null);
        setFailed(null);
        setStarting(problem.key);
        try {
            let response: Response;
            try {
                response = await fetch('/api/v1/service/action', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name: problem.unit, action: 'start' }),
                });
            } catch {
                showToast('warning', t('pnow.unknownResult', { name }));
                return;
            }
            if (!response.ok) {
                const error = await readApiError(response);
                if (isServiceActionOutcome(error)) setOutcome(error);
                else setFailed({ key: problem.key, text: apiErrorText(error, t, 'pnow.startFailed') });
                return;
            }
            let answer: unknown;
            try {
                answer = await response.json();
            } catch {
                // The answer could not be read: what the start came to is not
                // known. The state is read again below; nothing is sent twice.
                showToast('warning', t('pnow.unknownResult', { name }));
                return;
            }
            const note = readServiceActionNote(answer);
            if (note) setOutcome(note);
        } finally {
            setStarting(null);
            // Whatever came of it, every screen that shows components reads
            // again, this list included (it listens for "components").
            invalidate('components');
        }
    };

    // S4 R1 fix round: close again what the server owner undid, after the
    // panel's own question; the window shows the work, then the list reads
    // itself again. Nothing is sent twice. Second fix round: the panel runs it
    // apart from this page (202), so leaving the page neither cancels nor
    // half-does it; this window follows it until it ends, and a second press
    // while it runs follows the same run.
    const reclose = async (problem: Problem) => {
        const vars = problemVars(problem, t);
        const target = problem.action.to ?? '';
        const version = target === 'stock_pool' ? problem.name ?? '' : '';
        await confirmAction({
            title: t(`pnow.${problem.kind}.title` as TranslationKey, vars),
            message: t(`pnow.${problem.kind}.confirm` as TranslationKey, vars),
            confirmLabel: t(`pnow.${problem.kind}.action` as TranslationKey),
            progressTitle: t('pnow.reclose.progress'),
            action: async (report) => {
                report.steps([{ id: 'reclose', label: t('pnow.reclose.step'), state: 'running', since: Date.now() }]);
                const unknown = { state: 'unknown' as const, reason: t('pnow.unknownResult', { name: vars.name ?? '' }) };
                try {
                    const response = await fetch(RECLOSE_URL, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ target, version }),
                    });
                    if (!response.ok) {
                        return { state: 'failed', title: t('pnow.reclose.failed'), reason: apiErrorText(await readApiError(response), t, 'pnow.reclose.failed') };
                    }
                    let status: RecloseStatus;
                    try {
                        status = await response.json() as RecloseStatus;
                    } catch {
                        return unknown;
                    }
                    // Follow the run (reads only) until it ends; the answer
                    // stays on the panel if this page is left. A read that
                    // fails is tried again; when the run's end cannot be read
                    // the result is said as not known.
                    const until = Date.now() + RECLOSE_FOLLOW_MS;
                    let lastRead: 'known' | 'unknown' = 'known';
                    while (status?.running && Date.now() < until) {
                        await new Promise((resolve) => setTimeout(resolve, RECLOSE_POLL_MS));
                        const again = await readRemote(RECLOSE_URL, (raw) => raw as RecloseStatus);
                        lastRead = again.state;
                        if (again.state === 'known') status = again.value;
                    }
                    if (lastRead === 'unknown' || status?.running || status?.unknown || status?.target !== target || (status?.version ?? '') !== version) return unknown;
                    if (status.error) return { state: 'failed', title: t('pnow.reclose.failed'), reason: t('pnow.reclose.notRun', { reason: status.error }) };
                    return status.closed ? { state: 'done', message: t('pnow.reclose.done') } : { state: 'blocked', reason: t('pnow.reclose.still') };
                } catch {
                    return unknown;
                } finally {
                    void handle.retry();
                    void readLastReclose();
                }
            },
        });
    };

    // S4 R2a second fix round: a site's default memory limit fixed for the
    // server's earlier memory. The server's preview first (the sites whose
    // programs use more than the new default, as for any lowered limit), the
    // panel's own question with that list, then the apply with the list's
    // token: a list that changed meanwhile is refused and asked again.
    const applyDefault = async (problem: Problem) => {
        const vars = problemVars(problem, t);
        const send = (body: Record<string, unknown>) => fetch(SITE_MEMORY_DEFAULT_URL, {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
        });
        let preview: { sites_stopped?: string[]; sites_stopped_count?: number; stopped_token?: string; sites_stopped_items?: SiteStoppedItem[] } = {};
        try {
            const response = await send({ action: 'preview' });
            if (!response.ok) {
                setFailed({ key: problem.key, text: apiErrorText(await readApiError(response), t, 'pnow.site_memory_default.failed') });
                return;
            }
            preview = ((await response.json()) as { preview?: typeof preview }).preview ?? {};
        } catch {
            showToast('warning', t('pnow.unknownResult', { name: vars.name ?? '' }));
            return;
        }
        const stopped = preview.sites_stopped_count ?? 0;
        await confirmAction({
            title: t('pnow.site_memory_default.title', vars),
            // alpha.149 (lab CHECK 2): each site's line in the page's own words.
            message: [t('pnow.site_memory_default.confirm', vars), stopped > 0 ? sitesStoppedTitle(stopped, t) : '', ...siteStoppedLines(preview, t)].filter(Boolean).join('\n'),
            confirmLabel: t('pnow.site_memory_default.action'),
            progressTitle: t('pnow.site_memory_default.step'),
            action: async (report) => {
                report.steps([{ id: 'apply', label: t('pnow.site_memory_default.step'), state: 'running', since: Date.now() }]);
                try {
                    const response = await send({ action: 'apply', confirm_stopped: preview.stopped_token ?? '' });
                    if (!response.ok) {
                        return { state: 'failed', title: t('pnow.site_memory_default.failed'), reason: apiErrorText(await readApiError(response), t, 'pnow.site_memory_default.failed') };
                    }
                    return { state: 'done', message: t('pnow.site_memory_default.done') };
                } catch {
                    return { state: 'unknown', reason: t('pnow.unknownResult', { name: vars.name ?? '' }) };
                } finally {
                    void handle.retry();
                }
            },
        });
    };

    // Slice B1: Try again (bind port 1924 again in the panel; changes nothing on
    // the server) and Open the port (CelikPanel's firewall sync). One request,
    // the button busy until the answer; the list reads itself again after it.
    const dbToolsPort = async (problem: Problem, action: 'listen' | 'firewall') => {
        setFailed(null);
        setStarting(problem.key);
        try {
            const response = await fetch(DBTOOLS_PORT_URL, {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action }),
            });
            if (!response.ok) {
                setFailed({ key: problem.key, text: apiErrorText(await readApiError(response), t, 'pnow.dbtools.failed') });
                return;
            }
            // The answer is the door's state after the action; the list below
            // is read again either way, so an unreadable answer says nothing here.
            const answer = await response.json() as { state?: string };
            if (action === 'listen' && answer.state !== 'listening') setFailed({ key: problem.key, text: t('pnow.dbtools.stillHeld') });
        } catch {
            showToast('warning', t('pnow.unknownResult', { name: 'phpMyAdmin / phpPgAdmin' }));
        } finally {
            setStarting(null);
            void handle.retry();
        }
    };

    // R4a: Try again of the reach table's lines, and Turn on again of its
    // "off" lines (the same step with the owner's will: the unit and its
    // guard written and enabled again). The panel runs the step in the
    // request when no other change holds the server (else REACH_BUSY,
    // nothing changed) and answers the table's state after it; the list
    // reads itself again either way. Pressed twice, the second finds it done.
    const retryReach = async (problem: Problem) => {
        const turnOn = problem.action.kind === 'turn_on_reach';
        await followOperation({
            progressTitle: t(turnOn ? 'pnow.reach.turnOnProgress' : 'pnow.reach.progress'),
            action: async (report) => {
                report.steps([{ id: 'reach', label: t(turnOn ? 'pnow.reach.turnOnStep' : 'pnow.reach.step'), state: 'running', since: Date.now() }]);
                const title = t(problemTitleKey(problem), problemVars(problem, t));
                try {
                    // Fix round 9 (lab D4): the pressed line's key, so another site's line does not keep the
                    // press from being done.
                    const response = await fetch(REACH_URL, {
                        method: 'POST', headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify(turnOn ? { turn_on: true, key: problem.key } : { key: problem.key }),
                    });
                    if (!response.ok) return { state: 'failed', title, reason: apiErrorText(await readApiError(response), t, 'err.REACH_NOT_RUN') };
                    const answer = await response.json() as { state?: string; clear?: boolean };
                    return answer.clear === true ? { state: 'done', message: t(turnOn ? 'pnow.reach.turnedOn' : 'pnow.reach.done') } : { state: 'blocked', title, reason: t('pnow.reach.still') };
                } catch {
                    return { state: 'unknown', reason: t('pnow.reach.unknown') };
                } finally {
                    void handle.retry();
                }
            },
        });
    };

    // alpha.149: Apply again for database users the limits did not reach. The
    // panel runs it apart from this page (202); this window follows it with
    // reads only, and a second press while it runs follows the same run.
    const applyDbLimits = async (problem: Problem) => {
        const say = dbWords.say;
        const title = dbLimitsLine(problem, say).title;
        await followOperation({
            progressTitle: say('pnow.database_limits_unapplied.action'),
            action: async (report) => {
                report.steps([{ id: 'apply', label: say('pnow.database_limits_unapplied.step'), state: 'running', since: Date.now() }]);
                const unknown = { state: 'unknown' as const, reason: say('pnow.database_limits_unapplied.unknown') };
                type Run = { id?: string; running?: boolean; not_applied?: number };
                try {
                    const response = await fetch(DB_LIMITS_URL, { method: 'POST' });
                    if (!response.ok) return { state: 'failed', title, reason: apiErrorText(await readApiError(response), t, 'pnow.reclose.failed') };
                    let run = await response.json() as Run;
                    const started = run.id ?? '';
                    const until = Date.now() + RECLOSE_FOLLOW_MS;
                    while (run.running && Date.now() < until) {
                        await new Promise((resolve) => setTimeout(resolve, RECLOSE_POLL_MS));
                        const again = await readRemote(DB_LIMITS_URL, (raw) => raw as Run);
                        if (again.state === 'known') run = again.value;
                    }
                    // A run this window no longer sees (the panel restarted,
                    // finding 6) is never said to be done: not known yet.
                    if (!started || (run.id ?? '') !== started) return { state: 'unknown', reason: say('pnow.database_limits_unapplied.notKnownYet') };
                    if (run.running) return unknown;
                    return (run.not_applied ?? 0) === 0 ? { state: 'done', message: say('pnow.database_limits_unapplied.done') }
                        : { state: 'failed', title, reason: say('pnow.database_limits_unapplied.still', { n: run.not_applied ?? 0 }) };
                } catch {
                    return unknown;
                } finally {
                    void handle.retry();
                }
            },
        });
    };

    // alpha.150 (D-048): Try again for a site whose move did not bring it inside: the site's own
    // move, in the panel's own question and window (the site card's module, fetched on the press).
    const retryMove = async (problem: Problem) => {
        setFailed(null);
        setStarting(problem.key);
        try {
            const { retrySiteMove } = await import('./SiteLimitsCard');
            if (await retrySiteMove(problem.domain_id ?? 0, t) === 'unread') setFailed({ key: problem.key, text: t('slim.unreadLimits') });
        } catch {
            setFailed({ key: problem.key, text: t('slim.move.unknown') });
        } finally {
            setStarting(null);
            void handle.retry();
            invalidate('domains');
        }
    };

    const remote = handle.remote;
    if (remote.state === 'loading') {
        return quiet ? null : <p className="mb-4 text-sm text-fg-muted" data-problems-now="checking">{t('pnow.checking')}</p>;
    }
    const report = remote.state === 'known' ? remote.value : remote.previous?.value;
    if (!report) {
        if (quiet) return null;
        return (
            <div className="mb-4 flex flex-wrap items-center gap-3 rounded-xl border border-border bg-surface p-4 text-sm text-fg" data-problems-now="unknown" role="status">
                <AlertTriangle className="h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
                <span className="min-w-0 flex-1">{t('pnow.failed')}</span>
                <Button onClick={() => void handle.retry()} loading={handle.reading}>{t('pnow.retry')}</Button>
            </div>
        );
    }
    // The database limits line waits for its own words (finding 18).
    const problems = report.problems.filter((p) => !omit.includes(p.kind) && (p.kind !== 'database_limits_unapplied' || dbWords.ready));
    const unknown = report.unknown.filter((u) => !(omit.includes('service_stopped') && u.source === 'services'));
    // alpha.150 (D-048): one calm line while the panel moves sites into their limits by itself;
    // it reads again with the list and goes when the run ends. Nobody acts on it.
    const progress = report.site_move_progress;
    const moving = progress && (
        <p className="mb-2 text-sm text-fg-muted" role="status" data-problems-now-moving="">
            {t(autoMoveLineKey(progress.waiting) as TranslationKey, { done: progress.done, total: progress.total })}
        </p>
    );
    if (problems.length === 0 && unknown.length === 0 && !outcome) {
        if (moving) return <div className="mb-4">{moving}</div>;
        if (quiet) return null;
        return (
            <p className="mb-4 flex items-center gap-2 text-sm text-fg-muted" data-problems-now="none">
                <CheckCircle2 className="h-4 w-4 text-success" aria-hidden="true" />
                {t('pnow.none')}
            </p>
        );
    }
    if (problems.length === 0 && quiet && !outcome) return moving ? <div className="mb-4">{moving}</div> : null;

    return (
        <section className="mb-4" aria-labelledby="problems-now-title" data-problems-now={problems.length > 0 ? 'problems' : 'clear'}>
            {moving}
            {problems.length > 0 && (
                <>
                    <h2 id="problems-now-title" className="mb-2 text-sm font-semibold text-fg">{t('pnow.title')}</h2>
                    <ul className="divide-y divide-border overflow-hidden rounded-xl border border-border-strong bg-surface">
                        {problems.map((problem) => {
                            const critical = problem.severity === 'critical';
                            const Icon = critical ? XCircle : AlertTriangle;
                            const vars = problemVars(problem, t);
                            const dbLine = problem.kind === 'database_limits_unapplied' ? dbLimitsLine(problem, dbWords.say) : null;
                            const when = problem.since
                                ? t('pnow.since', { time: clock(problem.since) })
                                : problem.kind === 'service_stopped' && problem.observed_at ? t('pnow.seen', { time: clock(problem.observed_at) }) : '';
                            // alpha.145: webmail's local-server line (no address) offers no link: Roundcube's page has nothing for it.
                            const localWebmailLine = (problem.kind === 'webmail_address_kept' || problem.kind === 'webmail_address_refused') && !problem.subject;
                            const showLink = problem.action.kind === 'open' && problem.action.to !== here && !localWebmailLine;
                            return (
                                <li key={problem.key} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-start" data-problem={problem.kind} data-severity={problem.severity}>
                                    <Icon className={`mt-0.5 h-5 w-5 shrink-0 ${critical ? 'text-danger' : 'text-warning'}`} aria-hidden="true" />
                                    <div className="min-w-0 flex-1">
                                        <p className="text-sm font-semibold text-fg">
                                            {dbLine ? dbLine.title : t(problemTitleKey(problem), vars)}
                                            {when && <span className="ml-2 text-xs font-normal text-fg-subtle">{when}</span>}
                                        </p>
                                        {problem.kind === 'reach_seen' ? <ReachSeenBody problem={problem} t={t} />
                                            : <p className="mt-1 text-sm leading-6 text-fg-muted">{dbLine ? dbLine.body : t(problemBodyKey(problem), vars)}</p>}
                                        {dbLine?.why && <p className="mt-1 text-sm leading-6 text-fg" data-problem-db-limits-why="">{dbLine.why}</p>}
                                        {problem.kind === 'site_auto_move_failed' && (
                                            <p className="mt-1 text-sm leading-6 text-fg" data-problem-auto-move-why={problem.name ?? ''}>
                                                {t(autoMoveReasonKey({ state: problem.name, reason: problem.reason, part: problem.part, put_back: problem.put_back }) as TranslationKey)}
                                            </p>
                                        )}
                                        {problem.kind === 'disk_full' && (problem.holding_bytes ?? 0) > 0 && (
                                            <p className="mt-1 text-sm leading-6 text-fg" data-problem-holding="">{t('holding.disk', { size: sizeWord(problem.holding_bytes ?? 0, locale) })}</p>
                                        )}
                                        {problem.kind.startsWith('dbtools_port_') && problem.reason === 'firewall_open' && (
                                            // Slice B1 second fix round (point 2): the port the tools cannot use is still let in.
                                            <div className="mt-1 text-sm leading-6 text-fg" data-problem-dbtools-firewall-open="">
                                                <p>{t('pnow.dbtools.firewallOpen')}</p>
                                                <Button className="mt-2" loading={starting === problem.key} disabled={starting !== null} onClick={() => void dbToolsPort(problem, 'firewall')}>
                                                    {t('pnow.dbtools.firewallClose')}
                                                </Button>
                                            </div>
                                        )}
                                        {failed?.key === problem.key && <p className="mt-1 text-sm text-danger" role="alert">{failed.text}</p>}
                                        {problem.action.kind === 'reclose' && lastReclose && !lastReclose.running && (lastReclose.error || lastReclose.unknown)
                                            && lastReclose.target === problem.action.to
                                            && (lastReclose.version ?? '') === (problem.action.to === 'stock_pool' ? problem.name ?? '' : '') && (
                                            <p className="mt-1 text-sm text-fg" data-problem-reclose-last="">
                                                {lastReclose.error
                                                    ? `${t('pnow.reclose.lastFailed', { time: clock(lastReclose.at) })} ${t('pnow.reclose.notRun', { reason: lastReclose.error })}`
                                                    : t('pnow.reclose.unknown', { time: clock(lastReclose.at) })}
                                            </p>
                                        )}
                                    </div>
                                    {problem.action.kind === 'start_service' ? (
                                        <Button
                                            variant="primary"
                                            className="shrink-0 self-start"
                                            loading={starting === problem.key}
                                            disabled={starting !== null}
                                            onClick={() => void start(problem)}
                                        >
                                            {t('pnow.service_stopped.action')}
                                        </Button>
                                    ) : problem.action.kind === 'retry_move' ? (
                                        <Button className="shrink-0 self-start" loading={starting === problem.key} disabled={starting !== null} onClick={() => void retryMove(problem)} data-problem-retry-move="">
                                            {t('pnow.site_auto_move_failed.action')}
                                        </Button>
                                    ) : problem.action.kind === 'retry_dbtools_port' || problem.action.kind === 'open_dbtools_port' ? (
                                        <Button className="shrink-0 self-start" loading={starting === problem.key} disabled={starting !== null}
                                            onClick={() => void dbToolsPort(problem, problem.action.kind === 'retry_dbtools_port' ? 'listen' : 'firewall')} data-problem-dbtools-port="">
                                            {t(`pnow.${problem.kind}.action` as TranslationKey)}
                                        </Button>
                                    ) : problem.action.kind === 'retry_reach' || problem.action.kind === 'turn_on_reach' ? (
                                        <Button className="shrink-0 self-start" onClick={() => void retryReach(problem)} data-problem-retry-reach={problem.action.kind}>
                                            {t(`pnow.${problem.kind}.action` as TranslationKey)}
                                        </Button>
                                    ) : problem.action.kind === 'apply_default' ? (
                                        <Button className="shrink-0 self-start" onClick={() => void applyDefault(problem)} data-problem-apply-default="">
                                            {t('pnow.site_memory_default.action')}
                                        </Button>
                                    ) : problem.action.kind === 'apply_db_limits' ? (
                                        <Button className="shrink-0 self-start" onClick={() => void applyDbLimits(problem)} data-problem-apply-db-limits="">
                                            {dbWords.say('pnow.database_limits_unapplied.action')}
                                        </Button>
                                    ) : problem.action.kind === 'reclose' ? (
                                        <Button className="shrink-0 self-start" onClick={() => void reclose(problem)} data-problem-reclose="">
                                            {t(`pnow.${problem.kind}.action` as TranslationKey)}
                                        </Button>
                                    ) : showLink ? (
                                        <Link to={problem.action.to as string} className="shrink-0 self-start text-sm font-semibold text-primary max-sm:min-h-11" data-problem-link="">
                                            {problem.kind === 'disk_full' && (problem.holding_bytes ?? 0) > 0 ? t('holding.diskAction')
                                                : problem.kind === 'reach_start_refused' ? t('pnow.reach_start_refused.open') : t(problemActionKey(problem))}
                                        </Link>
                                    ) : null}
                                </li>
                            );
                        })}
                    </ul>
                </>
            )}
            <ServiceActionNotice outcome={outcome} onClose={() => setOutcome(null)} className="mt-3" />
            {unknown.length > 0 && !quiet && (
                <p className="mt-2 text-xs text-fg-subtle" data-problems-unknown="">
                    {t('pnow.notChecked', {
                        list: unknown.map((u) => `${t(`pnow.source.${u.source}` as TranslationKey)} (${t(`pnow.reason.${u.reason}` as TranslationKey)})`).join(', '),
                    })}
                </p>
            )}
        </section>
    );
}

// alpha.127: one quiet line on the Dashboard while open alerts are unseen
// (Monitoring lists them). It lives here, beside the list the Dashboard
// already loads, so the Dashboard does not pull in the Monitoring page.
// Gösterge Paneli'nde görülmemiş açık uyarı varken tek sakin satır.
export const ALERTS_URL = '/api/v1/metrics/alerts';

export function decodeUnseenOpenAlerts(raw: unknown): number {
    const body = raw as { alerts?: unknown } | null;
    if (!body || typeof body !== 'object' || !Array.isArray(body.alerts)) throw new Error('shape');
    return body.alerts.filter((a) => !!a && typeof a === 'object'
        && (a as { state?: unknown }).state === 'open' && (a as { seen?: unknown }).seen === false
        && isProblemKind((a as { kind?: unknown }).kind)).length;
}

export function AlertsNotice() {
    const { t } = useI18n();
    const handle = useRemote(ALERTS_URL, decodeUnseenOpenAlerts);
    const reread = handle.retry;
    useEffect(() => startVisibleReads(reread, REFRESH_MS, { setInterval: (callback, ms) => setInterval(callback, ms) as unknown as number, clearInterval: (id) => clearInterval(id) }), [reread]);
    const remote = handle.remote;
    const open = remote.state === 'known' ? remote.value : 0;
    if (open === 0) return null;
    return (
        <p className="mb-4 flex flex-wrap items-center gap-2 rounded-xl border border-border-strong bg-surface p-3 text-sm text-fg" data-alerts-notice={open}>
            <Bell className="h-4 w-4 text-warning" aria-hidden="true" />
            <span className="font-semibold">{t('pnow.alertsNew', { n: open })}</span>
            <Link to="/monitoring" className="ml-auto font-semibold text-primary max-sm:min-h-11">{t('pnow.cpu_sustained.action')}</Link>
        </p>
    );
}
