// SCREEN catalogue part "siteView" (R4b, 16 December 2026): the Problems now lines of the step that
// gives site units written before R4b the view of R4b in place - other customers hidden (the one
// list of hidden paths, the site account's own copy of the account files) - and restarts each
// running one once (pnow.site_view., one body per group of reason codes; {domain}: the units), and
// the tasks page's sentence of what a task no longer sees (stasks.view).
// A part of its own, so no existing part's budget is raised.
//
// EKRAN katalogu parçası "siteView": R4b'den önce yazılmış site birimlerine diğer müşterileri
// gizleyen korumayı yerinde veren adımın Şu anki sorunlar satırları.

export const enSiteViewScreens = {
    'pnow.site_view.title': 'Some site programs do not yet hide the server’s other customers',
    'pnow.site_view.title_start_failed': 'A site program did not run again after it got the protection that hides other customers',
    'pnow.site_view.body_start_failed': 'CelikPanel restarted these site programs once so that they no longer see the server’s other customers, and they are not running now: {domain}. Who acts: the administrator. Next: open the site’s program and press Start; if it stops again, sudo systemctl status <unit> and sudo journalctl -u <unit> on the server say why. This line leaves by itself once the program runs, at the next check within about an hour.',
    'pnow.site_view.body_waits': 'An operation on these programs or their sites, a move into a site’s limits or the panel’s update was running, so CelikPanel did not change them now: {domain}. Nobody needs to act: CelikPanel tries again at its next check, within about an hour.',
    'pnow.site_view.body_failed': 'CelikPanel could not give these site programs the protection that hides the server’s other customers; each stays as it was and keeps running: {domain}. Who acts: the administrator. Next: the Agent’s journal says why (sudo journalctl -u celikpanel-agent); CelikPanel tries again at its next check, within about an hour.',
    'pnow.site_view.body_owner': 'These unit files were changed on the server (or have no CelikPanel header), so CelikPanel keeps them as they are and did not give them the protection that hides the server’s other customers: {domain}. Who acts: the server owner. Next: let CelikPanel write the program again from the site’s page, or add to the unit yourself the two lines a program of this release carries (BindReadOnlyPaths= of the site account’s files under /etc/celikpanel-passwd and CelikPanel’s InaccessiblePaths= line).',
    'pnow.site_view.body_older': 'These units were written in an earlier form of the site sandbox, so CelikPanel does not change them by itself: {domain}. Who acts: the administrator. Next: give them the present form (AI and automation apps with “Apply the new sandbox” under Store → Catalog management, Node.js sites with “Move … sites into the sandbox” under Components → Node.js).',
    'pnow.site_view.body_unknown': 'These site programs could not be given the protection that hides the server’s other customers now: {domain}. The Agent’s journal holds the detail (sudo journalctl -u celikpanel-agent); CelikPanel looks at them again at its next check, within about an hour.',
    'pnow.site_view.action': 'Open Monitoring',
    // The tasks page, after what differs from cron (stasks.differences): what a task no longer sees.
    'stasks.view': 'A task sees no other customer of the server: only its own processes, only its own account among the accounts, none of the server’s mail, web or name server settings and logs; and where the server’s systemd can enforce it, it cannot listen on any port.',
} as const;

export type SiteViewScreenKey = keyof typeof enSiteViewScreens;
