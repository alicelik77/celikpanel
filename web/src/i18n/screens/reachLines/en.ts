// SCREEN catalogue part "reachLines" (R4a fix round, 3 Dec 2026): the reach
// table's Problems now lines the reviews added - the step that never ran,
// the owner's "off" states and their one press Turn on again, the owner's
// changed file without CelikPanel's sets, a refused program start and an
// owner entry no site has now; per site, what the table refused in the last 24 hours, and the
// customer's block on the site's card for port 25. A new part beside "reach", so no existing
// part's budget is raised.
//
// EKRAN katalogu parçası "reachLines": erişim tablosunun incelemelerden sonra
// eklenen Şu anki sorunlar satırları.

export const enReachLinesScreens = {
    'pnow.reach_not_run.title': 'The reach table was not put in place after the panel’s start',
    'pnow.reach_not_run.body': 'The server stayed busy or the agent did not answer, so websites are not yet limited in what they may reach on this server. Websites keep working. Press Try again; if it fails again, the agent’s journal says why (sudo journalctl -u celikpanel-agent | grep "site reach").',
    'pnow.reach_not_run.action': 'Try again',
    'pnow.reach_turned_off.body_removed': 'The file of celikpanel-reach.service was removed from this server and the table is not loaded, so websites on this server are not limited in what they may reach here and their programs can answer on any port. CelikPanel leaves it off. Press Turn on again: CelikPanel writes the file again, turns it on and loads the table.',
    'pnow.reach_off_loaded.title': 'The reach table is turned off for the next restart, but still in force',
    'pnow.reach_off_loaded.body': 'celikpanel-reach.service was turned off, but the table is still loaded: its limits hold until the server restarts, and CelikPanel keeps adding new programs’ ports to it meanwhile. After a restart websites are no longer limited. To keep it, press Turn on again. To finish turning it off now, run on the server: sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach',
    'pnow.reach_off_loaded.body_removed': 'The file of celikpanel-reach.service was removed from this server, but the table is still loaded: its limits hold until the server restarts, and CelikPanel keeps adding new programs’ ports to it meanwhile. To keep it, press Turn on again: CelikPanel writes the file again and turns it on. To finish turning it off now, run on the server: sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach',
    'pnow.reach_off_loaded.action': 'Turn on again',
    'pnow.reach_kept_sets_missing.title': 'New sites and programs are not added to the reach table',
    'pnow.reach_kept_sets_missing.body': 'The changed file {domain} that CelikPanel keeps lacks the sets CelikPanel keeps current (nft: {other}), so new programs are not started and new sites are not limited. Put CelikPanel’s text back or add those sets to your version, then press Try again.',
    'pnow.reach_kept_sets_missing.action': 'Try again',
    'pnow.reach_start_refused.title': 'A program of {domain} was not started',
    'pnow.reach_start_refused.title_stopped': 'A stopped program of {domain} has no entry in the reach table yet',
    'pnow.reach_start_refused.body_set': 'nft could not change the loaded reach table, so the program on port {other} was not started: {detail}. Press Try again: CelikPanel loads the table again from its records; then start the program on the site’s page.',
    'pnow.reach_start_refused.body_record': 'CelikPanel could not write its record of the reach table on this server, so the program on port {other} was not started: {detail}. Check that the disk has room (df -h /), press Try again, then start the program on the site’s page.',
    'pnow.reach_start_refused.body_kept_file': 'The reach table file was changed on this server and CelikPanel keeps it as it is; it lacks port {other}, so the program was not started. Put CelikPanel’s text back or add the port to the file, press Try again, then start the program on the site’s page.',
    'pnow.reach_start_refused.body_port_held': 'The program on port {other} was not started: {detail}. Then start it on the site’s page.',
    'pnow.reach_start_refused.body_stopped': 'The program on port {other} stays stopped and its entry could not be written: {detail}. Nothing is refused while it is stopped. Started from the panel, it gets its entry first; started any other way (by hand, or at a restart of the server), it runs without it and answers no one here. Press Try again to write it now.',
    'pnow.reach_start_refused.action': 'Try again',
    'pnow.reach_start_refused.open': 'Open the site',
    'pnow.reach_owner_entry_unused.title': 'Your additions to the reach table name an account no site has',
    'pnow.reach_owner_entry_unused.body': '{domain} gives account number {value} the ports {other}, but no website on this server has that account now (its site was deleted). A site made later with that number would get them. If they are not needed, remove the line, then run on the server: sudo nft -f {domain}',
    'pnow.reach.turnOnProgress': 'Turning the reach table on again',
    'pnow.reach.turnOnStep': 'CelikPanel writes what is missing, turns celikpanel-reach.service and its guard on and loads the table',
    'pnow.reach.turnedOn': 'The reach table is on and loaded.',
    // Per site, what the table refused in the last 24 hours (review L-B2 (b)); the screen builds
    // the line from these. Nothing is offered to copy (fourth fix round, N3).
    'pnow.reach_seen.title': 'The code of {domain} was refused port {port} on this server',
    'pnow.reach_seen.title_dropped': 'A program of {domain} answered on port {port}, which is not its own',
    'pnow.reach_seen.mail': 'Port 25: it tried to hand mail to this server without signing in. Mail from this server must be sent signed in, so it is refused. The site’s owner sends through port 587 with a mailbox’s name and password, or through an outside provider on 465 or 587 where this server’s own 587 also refuses websites (the mail rule); the site’s card tells them. Nothing for you to change.',
    'pnow.reach_seen.refused': 'Its code tried to reach port {port} here and was refused.',
    'pnow.reach_seen.dropped': 'Something connected to it there (a program of this server, or a client from outside where the firewall lets it in), and its answers were dropped because the port is not recorded as its own.',
    'pnow.reach_seen.kind_closed': 'Port {port} is closed to websites on purpose: a service of this server that websites must not reach (a site’s code writes its own files directly, never through SSH to this server); only the server’s owner can open it to a site, with an entry for that site’s account in {file}.',
    'pnow.reach_seen.kind_site': 'Port {port} is the program of {holder}. A site reaches another site by its public name, never on its program’s port.',
    'pnow.reach_seen.kind_service': 'Port {port} is a service of this server (root or a system account listens there).',
    'pnow.reach_seen.kind_account': 'A program of another account on this server listens on port {port}.',
    'pnow.reach_seen.kind_nothing': 'No other TCP program listens on port {port} here right now; a service that is stopped at this moment, or one that uses UDP, would not show here.',
    'pnow.reach_seen.owner_reach': 'If this site must reach it, the server’s owner adds an entry for the site’s account number {account} to the owner’s file {file}; the notes at the top of that file say how.',
    'pnow.reach_seen.owner_listen': 'If its program must answer there, the server’s owner adds an entry for the site’s account number {account} to the owner’s file {file}; the notes at the top of that file say how.',
    'pnow.reach_seen_more.title': '{value} more refusals of websites’ code on this server',
    'pnow.reach_seen_more.body': 'The lines above name the first 20; the others appear as those leave. On the server, sudo nft list set inet celikpanel_reach reach_seen lists every one.',
    'pnow.reach_seen_scan.title': 'The code of {domain} tried {value} different ports on this server',
    'pnow.reach_seen_scan.body': 'In the last day this site’s code tried {value} different ports here; that is what a scan looks like. The first ten: {list}. Nothing is offered to open them. Check the site’s code and programs, and suspend the site if it goes on. This line leaves 24 hours after the last refusal.',
    // The customer's block on the site's card (review L-B2 (c)): port 25 only, plain words.
    'slim.reachMail.title': 'This site’s mail is not sent this way',
    'slim.reachMail.body': 'The site’s code (a contact form or a mail plugin) tried to hand mail to the server without signing in, and the server refused it: mail must be sent signed in. In the site’s mail settings, send through port 587 with a mailbox’s name and password; if this server refuses the site there too, send through an outside mail provider on port 465 or 587. Nothing else on the site is affected.',
} as const;

export type ReachLinesScreenKey = keyof typeof enReachLinesScreens;
