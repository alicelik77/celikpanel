// SCREEN catalogue part "reach" (R4a, 2 Dec 2026): what websites may reach
// on their own server (docs/SITE-SANDBOX.md, "The reach table"). The lines of
// the reach table in Problems now (pnow.reach_*, pnow.reach.*) and the
// refusals of its Try again (err.REACH_*), the server owner's own entries on
// the administrator's site card (slim.reach.*), and the sentences on the
// screens of programs' ports and of the cache servers (reach.*), with the
// words of an app that could not be given its entry
// (svcapps.reason.reach_entry, nodesandbox.why.reach_entry; an uploaded
// program's, runtime.reason.reach_entry, is in "runtimeApps" with its other
// reasons). A new part, so no existing part's budget is raised.
//
// EKRAN katalogu parçası "reach": web sitelerinin kendi sunucularında nelere
// ulaşabileceği (erişim tablosu).

export const enReachScreens = {
    'pnow.reach_not_installed.title': 'Websites are not yet limited in what they may reach on this server',
    'pnow.reach_not_installed.body': 'CelikPanel could not put its reach table in place: {domain}. Websites keep working. Press Try again; if it fails again, the agent’s journal says why (sudo journalctl -u celikpanel-agent | grep "site reach").',
    'pnow.reach_not_installed.action': 'Try again',
    'pnow.reach_missing.title': 'The reach table is not loaded',
    'pnow.reach_missing.body': 'Someone ran nft flush ruleset on this server, or the table was not loaded at boot, so websites can reach this server’s other services, such as Redis and the mail signing service. Websites keep working. celikpanel-reach-guard.timer loads it again within a minute while celikpanel-reach.service is on; if this line stays, press Try again, or run sudo systemctl restart celikpanel-reach.service on the server (sudo systemctl status celikpanel-reach.service says why it could not load).',
    'pnow.reach_missing.action': 'Try again',
    'pnow.reach_not_loadable.title': 'nft refuses the reach table',
    'pnow.reach_not_loadable.body': 'nft refuses {other}: {domain}. Websites keep working, but while the table is not loaded they can reach this server’s other services. On the server, sudo nft -c -f {other} shows the line. If the file was changed on this server, put CelikPanel’s text back, then press Try again.',
    'pnow.reach_not_loadable.action': 'Try again',
    'pnow.reach_turned_off.title': 'The server owner turned the reach table off',
    'pnow.reach_turned_off.body': 'celikpanel-reach.service is turned off and the table is not loaded, so websites on this server are not limited in what they may reach here and their programs can answer on any port. CelikPanel leaves it off. Press Turn on again to turn it on and load it, or run on the server: sudo systemctl enable celikpanel-reach.service && sudo systemctl restart celikpanel-reach.service && sudo systemctl enable --now celikpanel-reach-guard.timer',
    'pnow.reach_turned_off.action': 'Turn on again',
    'pnow.reach_file_changed.title': 'The reach table file was changed on this server',
    'pnow.reach_file_changed.body': 'CelikPanel keeps {domain} as it is and loads it, so a new website program whose port is not in it does not start. Put CelikPanel’s text back (it is in {other}) or add the port to the file, then press Try again.',
    'pnow.reach_file_changed.action': 'Try again',
    'pnow.reach_owner_file_broken.title': 'Your additions to the reach table are not loaded',
    'pnow.reach_owner_file_broken.body': 'nft refuses {domain}: {other}. CelikPanel’s table stays in force without them, so what that file allows websites is refused now. Correct the file, then press Try again (or run sudo nft -f {domain} on the server).',
    'pnow.reach_owner_file_broken.action': 'Try again',
    'pnow.reach_entry_failed.title': '{domain} is not in the reach table',
    'pnow.reach_entry_failed.body': 'The site’s system account could not be checked, so its programs and PHP can still reach this server’s other services. Open the site to see what is wrong with its account, then press Try again.',
    'pnow.reach_entry_failed.action': 'Try again',
    'pnow.reach.progress': 'Bringing the reach table up to date',
    'pnow.reach.step': 'CelikPanel writes the reach table and loads it',
    'pnow.reach.done': 'The reach table is in place.',
    'pnow.reach.still': 'CelikPanel did what it can, but the line is still there: its words say what to do next on the server.',
    'pnow.reach.unknown': 'The panel did not answer in time, so whether the table was brought up to date is not known. The list reads itself again; press Try again if the line stays.',
    'err.REACH_BUSY': 'Another change is running on this server. Nothing was changed. Press Try again when it has finished.',
    'err.REACH_NOT_RUN': 'The agent did not answer, so the reach table was not brought up to date. Nothing else was changed. Press Try again in a minute; if it fails again, the agent’s journal says why (sudo journalctl -u celikpanel-agent | grep "site reach").',
    // The administrator's site card: the server owner's own entries, read-only.
    'slim.reach.title': 'What this site’s programs may reach on this server',
    'slim.reach.ownerPorts': 'The server owner also lets this site’s programs reach these ports here: {list}.',
    'slim.reach.ownerAny': 'The server owner lets every site’s programs reach these ports here, except the ports CelikPanel keeps closed to websites: {list}.',
    'slim.reach.file': 'They are set in {file} on the server, which CelikPanel never changes.',
    // The screens of programs' ports and of the cache servers.
    'reach.portOnly': 'The app can answer only on this port: connections to any other port it opens do not reach it.',
    'reach.cache': 'Websites on this server cannot reach this cache server: their programs and PHP reach only this server’s web, mail, DNS and database services and their own ports. The server owner can let a site in (/etc/celikpanel-reach/allow.nft).',
    'reach.tasksMail': 'A site’s tasks and programs can hold at most four mail connections to this server at a time.',
    'svcapps.reason.reach_entry': 'CelikPanel could not let this app answer on its own port on this server, so it was not started and nothing else was changed. The server’s administrator sees why in Monitoring; once it is corrected there, try again.',
    'nodesandbox.why.reach_entry': 'it could not be given its port on this server',
    // A Node.js site's Start refused (fourth fix round, N-M7): the Agent's reason as a code.
    'err.APP_REACH_ENTRY': 'CelikPanel could not give this program its port on this server, so it was not started and nothing else was changed. The server’s administrator sees why in Monitoring; once it is corrected there, try again.',
    'err.APP_REACH_ENTRY.held': 'Port {port} is in use by another program on this server, so it was not given to this program and nothing was changed. Choose another port in the site’s hosting settings (left empty, the panel picks a free one), or ask the server’s administrator to free that one; then try again.',
    // An uploaded program's Start or Restart refused (the Programs tab's refusal and its progress
    // window): the Agent's English sentence is not shown; a running program keeps running.
    'err.RUNTIME_APP.reach_entry': 'Nothing was changed: CelikPanel could not give this program its port on this server. The server’s administrator sees why in Monitoring; once it is corrected there, try again.',
} as const;

export type ReachScreenKey = keyof typeof enReachScreens;
