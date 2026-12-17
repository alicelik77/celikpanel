// SCREEN catalogue part "siteTasksProblems" (alpha.150, split out of
// "siteTasks" and "problemsNow" when their words filled them): the Problems
// now lines of sites' scheduled tasks and their side doors - cron.allow,
// crontabs that came back, held tasks, lingering, a site account's own
// service manager, a move into a site's limits that did not finish (pnow.;
// alpha.150 removed "Move all": sites move by themselves, D-048); since fix
// round 4 also the site card's way back into cron by hand for a kept tasks move record
// (slim.tasks.unresolved), which that line opens.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
// Since the R7 second fix round (17 December 2026) also the Problems now line of a site program
// whose own account files could not be bound again for longer than ten minutes
// (pnow.site_view.*_repair_failed), placed here by size only.
//
// EKRAN katalogu parçası "siteTasksProblems": sitelerin zamanlanmış
// görevlerinin "Şu anki sorunlar" satırları.

export const enSiteTasksProblemsScreens = {
    'pnow.site_move_kept.title': 'A move into a site’s limits did not finish: {domain}',
    'pnow.site_move_kept.body': 'A program may be stopped, or the site’s scheduled tasks may not run; no site is moved until this is settled. The site’s card says what to do.',
    'pnow.site_move_kept.action': 'Open the site',
    'pnow.site_tasks_held.title': 'Scheduled tasks held: {value} sites',
    'pnow.site_tasks_held.body': 'The scheduled tasks of these sites do not run while their limits file is missing ({other}), also after a restart of the server: {domain}. The administrator saves the subscription’s limits; the tasks run again at their next time once the file is back. A file put back by hand needs sudo systemctl daemon-reload too.',
    'pnow.site_tasks_held.action': 'Open Monitoring',
    'pnow.site_lingering.title': 'Site accounts keep their own programs running',
    'pnow.site_lingering.body': 'These accounts linger, so programs they started keep running outside their limits: {domain}. The server owner ends it with: {other}',
    'pnow.site_lingering.action': 'Open Monitoring',
    'pnow.site_user_manager_open.title': 'Site accounts can start their own service manager',
    'pnow.site_user_manager_open.body': 'When these accounts sign in with SFTP, their own service manager can start and run programs outside their limits: {domain}. The server owner closes it with: sudo systemctl mask {other}',
    'pnow.site_user_manager_open.action': 'Open Monitoring',
    'pnow.cron_allow_lists_sites.title': 'Cron is open again to sites inside their limits',
    'pnow.cron_allow_lists_sites.body': 'The server owner’s {other} lets these accounts use cron: {domain}. Jobs they add run outside their limits. The server owner removes those names from the file.',
    'pnow.cron_allow_lists_sites.action': 'Open Monitoring',
    'pnow.cron_not_closed.title': 'Cron is not closed to sites inside their limits',
    'pnow.cron_not_closed.body': 'CelikPanel did not write {domain}, so these sites’ own code can still add cron jobs that run outside their limits ({other}). The server owner checks the file; CelikPanel tries again at its next start.',
    'pnow.cron_not_closed.action': 'Open Monitoring',
    'pnow.cron_owner_removed.title': '/etc/cron.allow was deleted on this server',
    'pnow.cron_owner_removed.body': 'The sites whose tasks run inside their limits can use cron again, outside them. CelikPanel does not write the file again by itself.',
    'pnow.cron_owner_removed.confirm': 'CelikPanel writes /etc/cron.allow again: every account that may use cron now keeps it, except these sites’ accounts.',
    'pnow.cron_owner_removed.action': 'Close it again',
    'pnow.site_crontab_returned.title': 'A crontab was made again for sites inside their limits',
    'pnow.site_crontab_returned.body': 'These accounts have a crontab again ({value} lines in all), made by root: {domain}. Its lines run outside the sites’ limits. The server owner moves them into the site’s Scheduled tasks or removes the file (crontab -r is refused for these accounts; it is in /var/spool/cron/crontabs, or /var/spool/cron with cronie).',
    'pnow.site_crontab_returned.action': 'Open Monitoring',
    'pnow.site_crontab_by_site.title': 'Sites inside their limits have a crontab again',
    'pnow.site_crontab_by_site.body': 'These accounts have a crontab again ({value} lines in all): {domain}. Cron let them in, so the sites’ own code can have made it, and its lines run outside the limits. The server owner keeps the accounts out of cron, then removes the file (in /var/spool/cron/crontabs, or /var/spool/cron with cronie).',
    'pnow.site_crontab_by_site.action': 'Open Monitoring',
    'pnow.linger_owner_removed.title': 'The lingering rule was deleted on this server',
    'pnow.linger_owner_removed.body': 'Site accounts can switch lingering on for themselves again and keep programs running outside their limits. CelikPanel does not write the rule again by itself.',
    'pnow.linger_owner_removed.confirm': 'CelikPanel writes its polkit rule again: only administrators and root may switch lingering on for themselves.',
    'pnow.linger_owner_removed.action': 'Close it again',
    'pnow.linger_not_closed.title': 'Lingering is not closed to site accounts',
    'pnow.linger_not_closed.body': 'CelikPanel’s polkit rule is not in place ({domain}): it was changed on the server, or could not be written ({other}). Site accounts may keep their own programs running outside their limits. The server owner checks the file.',
    'pnow.linger_not_closed.action': 'Open Monitoring',
    // The site card's way back into cron by hand for a kept tasks move record
    // (the record Problems now's site_move_kept line opens); moved here from
    // "siteTasks" in fix round 4, whose Turkish file had no room left.
    'slim.tasks.unresolved': 'It is this site’s scheduled tasks (step {step}): their record keeps the crontab, so nothing is lost. The administrator presses Try again; CelikPanel also tries at its next start. If Try again cannot finish it, the server owner puts the tasks back into cron by hand, each step only if the one before worked (the timers off, then the task file as it is now as the account’s crontab, so a task switched off on the server comes back as the task file has it; it stops, changing nothing, while the account has a crontab, and can be run again after a stop): {steps} Then the administrator presses Try again: it finds the crontab back, removes the timer files left and the record, and lets the account use cron, so sites can be moved again.',
    // alpha.164: the Scheduled tasks screen's refusals of a time it cannot run
    // and of a task without a command; here because the Turkish file of
    // "siteTasks" has no room left.
    'err.CRON_SCHEDULE_UNSUPPORTED': 'This time cannot be used here, so nothing was saved. Write the time as five fields (minute, hour, day of the month, month, day of the week), for example 0 3 * * * for every day at 03:00, or choose one from the list. Words such as @reboot or @daily are not accepted here.',
    'err.CRON_COMMAND_EMPTY': 'The task has no command, so nothing was saved. Write the command the task runs, then save again.',
    'err.SETTING_ABOVE_LIMIT.cron_min_interval': 'Nothing was saved: this time runs the task as often as every {value} minutes, and on this site two runs of a task must be at least {limit} minutes apart. Choose a time with at least {limit} minutes between runs, for example once an hour, or ask your provider to allow less.',
    'err.SETTING_ABOVE_LIMIT.cron_max_jobs': 'Nothing was saved: this site may have at most {limit} scheduled tasks. Delete a task that is no longer needed, or ask your provider for more.',
    'pnow.site_view.title_repair_failed': 'Some site programs read every account’s name on this server',
    'pnow.site_view.body_repair_failed': 'After /etc/passwd or /etc/group was replaced, CelikPanel could not bind these programs’ own copies again for more than ten minutes, also after it restarted them once: {domain}. They keep running, but read every account’s name and home folder (never their files). CelikPanel tries again at each account change and every ten minutes, and restarts each at most once in ten minutes. Who acts: the administrator. Next: the Agent’s journal says why (sudo journalctl -u celikpanel-agent | grep "site account views"); once the cause is dealt with, restart the program from its page. This line goes once a repair succeeds or the program stops.',
};

export type SiteTasksProblemsScreenKey = keyof typeof enSiteTasksProblemsScreens;
