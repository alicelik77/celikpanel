// SCREEN catalogue part "reachAdmin" (R4a second fix round, 3 Dec 2026): the
// reach table's Problems now lines for the administrator that the second
// boundary review added - this server's own settings the table depends on
// (SYN cookies, the start of the ports any account may use), a Node.js
// program that still runs as the web server's account, a site whose programs
// hold many ports that are not theirs - and the refusal of a new website whose account could not be limited
// (err.REACH_SITE_REFUSED: whoever adds a site may read it, so it names no
// path, table or command). A new part beside "reach" and "reachLines", so no
// existing part's budget is raised.
//
// EKRAN katalogu parçası "reachAdmin": erişim tablosunun ikinci sınır
// incelemesinden sonra eklenen, yalnız yöneticinin okuduğu satırları.

export const enReachAdminScreens = {
    'pnow.reach_syncookies_always.title': 'The reach table leaves one check out: this server answers every connection with a SYN cookie',
    'pnow.reach_syncookies_always.body': 'net.ipv4.tcp_syncookies is 2 on this server, so the table cannot tell which program answers a new TCP connection and leaves that check out: a site’s program listening on a free port that is not its own can receive what a program of this server sends first on that port (a password, a request with credentials); its answers are still refused. Everything else in the table holds. Until CelikPanel noticed the change and wrote the table again (up to about five and a half minutes; after a restart, until the panel’s first step), programs of this server could not connect over TCP to its services on ports from 1024 up, such as the databases and the mail filters. The server owner sets it back to 1, the kernel’s default: sudo sysctl -w net.ipv4.tcp_syncookies=1, and keeps it after a restart with the line net.ipv4.tcp_syncookies=1 in /etc/sysctl.d/99-tcp-syncookies.conf. CelikPanel notices within a few minutes, puts the check back by itself and this line goes.',
    'pnow.reach_web_account.title': 'The Node.js program of {domain} runs as the web server’s account, outside every website limit',
    'pnow.reach_web_account.body': 'It was made by an earlier version, when programs ran as the shared web server account ({other}). The reach table and the port guard judge each site’s own account, so this program is limited by neither: it can reach this server’s other services and other sites’ programs, and answer on any free port. Open the site and, in its Site section, press “Run under the site’s own user”: its files move to that user, it restarts, and everything is put back if it does not answer. If that does not work, remove the program and add it again: a new program runs as the site’s own user. This line goes when it does.',
    'pnow.reach_web_account.action': 'Open the site',
    'pnow.reach_wide_listen.title': 'The programs of {domain} listen on {value} ports of this server that are not theirs',
    'pnow.reach_wide_listen.body': 'The first ten: {list}. Programs of this server cannot connect to them there, but while this site holds them no new program on this server can be given one of those ports, and a program whose port it holds cannot start. Open the site and stop its programs, or suspend the site if it goes on. This line goes within five minutes after it lets them go.',
    'pnow.reach_wide_listen.action': 'Open the site',
    'pnow.reach_low_port_start.title': 'Accounts that are not root may use ports from {value} on this server, below the usual 1024',
    'pnow.reach_low_port_start.body': 'net.ipv4.ip_unprivileged_port_start is {value}, so a site’s program can also listen on a free port below 1024. Toward this server the reach table follows the setting; toward clients outside this server such a program can answer through SYN cookies (while that port is flooded, or with tcp_syncookies at 2) wherever the firewall lets them in. The server owner sets it back: sudo sysctl -w net.ipv4.ip_unprivileged_port_start=1024, and keeps it after a restart with that line in /etc/sysctl.d/99-unprivileged-port-start.conf. CelikPanel notices within a few minutes and this line goes.',
    // Third fix round (N-S2): the second kind of "entry failed" - limited, without its programs' ports.
    'pnow.reach_ports_unproven.title': '{domain} is limited, but its programs’ ports have no entry',
    'pnow.reach_ports_unproven.body': 'The site’s system account is in the reach table, so its code is limited, but it could not be proven to be this site’s account ({detail}). Until it is, the site’s programs answer no one on this server, the web server included. Open the site to see what is wrong with its account, then press Try again.',
    'pnow.reach_ports_unproven.action': 'Try again',
    'pnow.reach_seen.kind_unproven': 'This site’s programs have no entry for their ports until its account is proven to be the site’s (the line about its account says why).',
    // Third fix round (N-M6): the owner masked the boot unit or the guard's timer ({domain}: what is masked).
    'pnow.reach_turned_off.body_masked': 'Masked on this server: {domain}. The table is not loaded, so websites on this server are not limited in what they may reach here and their programs can answer on any port. Turn on again cannot undo a mask, so it does nothing until you run on the server: sudo systemctl unmask {domain}; then press Turn on again.',
    'pnow.reach_off_loaded.body_masked': 'Masked on this server: {domain}. The table is still loaded: its limits hold until the server restarts, and CelikPanel keeps adding new programs’ ports to it meanwhile. Turn on again cannot undo a mask, so it does nothing until you run on the server: sudo systemctl unmask {domain}; then press Turn on again.',
    // Third fix round (N-M8): the table is gone while the guard's timer is not on.
    'pnow.reach_missing.body_noguard': 'Someone ran nft flush ruleset on this server, or the table was not loaded at boot, so websites can reach this server’s other services, such as Redis and the mail signing service. Websites keep working. celikpanel-reach-guard.timer, which would load it again, is not turned on on this server, so it stays so until it is loaded: press Try again, or run sudo systemctl restart celikpanel-reach.service on the server. sudo systemctl enable --now celikpanel-reach-guard.timer turns the guard on again.',
    'err.REACH_SITE_REFUSED': 'The new website was not created: CelikPanel could not put its account inside the limits every website on this server runs in. Try again in a minute; if it is refused again, the server’s administrator finds why in the agent’s journal on the server.',
} as const;

export type ReachAdminScreenKey = keyof typeof enReachAdminScreens;
