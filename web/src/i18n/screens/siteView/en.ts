// SCREEN catalogue part "siteView" (R4b, 16 December 2026): the Problems now lines of the step that
// gives site units written before R4b the view of R4b in place - other customers' processes and
// accounts hidden (the one list of hidden paths, the site account's own copy of the account
// files) - and restarts each running one once (pnow.site_view., one body per group of reason codes; {domain}: the units), and
// the tasks page's sentence of what a task no longer sees (stasks.view, or stasks.viewPending while
// the site's tasks were not made again by this release).
// A part of its own, so no existing part's budget is raised.
//
// EKRAN katalogu parçası "siteView": R4b'den önce yazılmış site birimlerine diğer müşterilerin
// süreçlerini ve hesaplarını gizleyen korumayı yerinde veren adımın Şu anki sorunlar satırları.

export const enSiteViewScreens = {
    'pnow.site_view.title': 'Some site programs do not yet hide other customers’ processes and accounts',
    // Lab of 17 Dec 2026: the waits group did not look at the units (an operation, a move or the update ran).
    'pnow.site_view.title_waits': 'CelikPanel has not checked yet whether these site programs hide other customers’ processes and accounts',
    'pnow.site_view.title_start_failed': 'A site program did not run again after it got the protection that hides other customers’ processes and accounts',
    'pnow.site_view.body_start_failed': 'CelikPanel restarted these site programs once to give them the protection that hides other customers’ processes and accounts, and they are not running now: {domain}. Who acts: the administrator. Next: on the server, sudo systemctl status <unit> and sudo journalctl -u <unit> say why; once the cause is dealt with, write the program again from its page and start it there (a site’s own PHP: open its PHP settings and press Apply beside its PHP version, which restarts it). This line goes by itself at the next check, within about an hour, once the unit runs, or once it is written again, switched off or removed.',
    'pnow.site_view.body_waits': 'An operation on these programs or their sites, a move into a site’s limits or the panel’s update was running, so CelikPanel did not change them now: {domain}. Nobody needs to act: CelikPanel tries again at its next check, within about an hour.',
    'pnow.site_view.body_waits_run': 'A move into a site’s limits or the panel’s update was running, so CelikPanel did not look at the site programs now. Nobody needs to act: CelikPanel tries again at its next check, within about an hour.',
    'pnow.site_view.body_failed': 'CelikPanel could not give these site programs or tasks the protection that hides other customers’ processes and accounts; each stays as it was and keeps running: {domain}. CelikPanel tries again by itself at its next check, within about an hour, and at each check after it: a unit file that could not be read or written, the account’s filtered files, a site’s tasks (celikcron-<site>-*) and systemd’s reading of the files again pass once their cause is gone (a full disk, a read-only file system), and this line then goes. Who acts: the administrator, when the line is still here after the next check, and always for a unit whose form CelikPanel does not recognise, which retrying does not change. Next: the Agent’s journal says which and why (sudo journalctl -u celikpanel-agent); deal with that cause, or write the program again from its page (a site’s own PHP: Apply beside its PHP version; a site’s tasks: save them again).',
    'pnow.site_view.body_failed_run': 'CelikPanel could not read the site programs’ unit files or the record of an earlier move, so it may not have looked at every program; each keeps running as it was. CelikPanel tries again by itself at its next check, within about an hour. Who acts: the administrator, when the line is still here after the next check. Next: the Agent’s journal says why (sudo journalctl -u celikpanel-agent).',
    'pnow.site_view.body_owner': 'These unit files were changed on the server (or have no CelikPanel header), so CelikPanel keeps them as they are and did not give them this release’s form, with its current list of folders hidden from sites: {domain}. Who acts: the server owner. Next: let CelikPanel write the program again from the site’s page, or add to the unit yourself the two lines a program of this release carries (BindReadOnlyPaths= of the site account’s files under /etc/celikpanel-passwd and CelikPanel’s InaccessiblePaths= line).',
    'pnow.site_view.body_older': 'These units were written in an earlier form of the site sandbox, so CelikPanel does not change them by itself: {domain}. Who acts: the administrator. Next: give them the present form (AI and automation apps with “Apply the new sandbox” under Store → Catalog management, Node.js sites with “Move … sites into the sandbox” under Components → Node.js).',
    'pnow.site_view.body_unknown': 'These site programs could not be given the protection that hides other customers’ processes and accounts now: {domain}. The Agent’s journal holds the detail (sudo journalctl -u celikpanel-agent); CelikPanel looks at them again at its next check, within about an hour.',
    'pnow.site_view.body_unknown_run': 'The site programs could not be checked now. The Agent’s journal holds the detail (sudo journalctl -u celikpanel-agent); CelikPanel looks at them again at its next check, within about an hour.',
    // R4c: a folder below which sites' folders are bound could not be made a mount point of its own, or binds stay hidden below it ({domain}: the folders).
    'pnow.site_view.title_mount_table': 'Other sites’ folder names can show inside site programs on this server',
    // R4c6: its body (pnow.site_view.body_mount_table) is in the part "siteStep", which has room.
    'pnow.site_view.action': 'Open Monitoring',
    // The tasks page, after what differs from cron (stasks.differences): what a task no longer sees.
    // R4b correction round: shown instead of stasks.view while the site's tasks were not made again by
    // this release (a render that failed or has not run yet).
    'stasks.viewPending': 'This site’s tasks were not made again by this release yet, so they may still run as an earlier release made them, without the protection described here. Nobody needs to act at first: CelikPanel tries again at each check, within about an hour, and saving the tasks makes them again too; if Problems now names this site’s tasks, the administrator follows that line.',
    'stasks.view': 'A task sees only its own processes, only its own account among the customers’ accounts, and none of the server’s mail, web or name server settings and logs; it cannot list or read the other sites’ folders. Its /tmp and /var/tmp are its own and are emptied when a run ends: keep what must last until the next run in the site’s folder. Where the server’s systemd can enforce it, a task cannot listen on any port, nor bind a local port for its own outgoing connections; a program that must keep running or listen belongs under the site’s Programs.',
} as const;

export type SiteViewScreenKey = keyof typeof enSiteViewScreens;
