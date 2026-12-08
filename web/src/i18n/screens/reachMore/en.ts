// SCREEN catalogue part "reachMore" (R4a fifth fix round, 3 Dec 2026): the
// reach table's Problems now lines the fifth fix round added - a site refused
// while the list of refused attempts was full, that list nearly full, and a
// fixed closed port inside the kernel's local port range. A new part beside
// "reach", "reachLines" and "reachAdmin", so no existing part's budget is
// raised. Round 5c added the words for a closed port nothing opens to a site.
//
// EKRAN katalogu parçası "reachMore": erişim tablosunun beşinci düzeltme
// turunda eklenen satırları.

export const enReachMoreScreens = {
    // S-5: refused while the list of refused attempts was full.
    'pnow.reach_seen.title_unlisted': 'The code of {domain} was refused on this server; its ports are not listed',
    'pnow.reach_seen.unlisted': 'Attempts of this site were refused; their ports are not listed because the list of refused attempts was full at the time. That does not make this site the cause: while the list is nearly full, its own line names the site that filled it and says what to do.',
    // Round 5c (S-A3): a closed port nothing in the owner's file opens (the panel's, the mail system's,
    // the DNS server's, the database tools'; FTP's since round 5d, S2); "kind_closed" stays for Redis,
    // Memcached and SSH. Round 5d (M7): no "trusts programs on this server".
    'pnow.reach_seen.kind_closed_never': 'Port {port} is closed to websites on purpose and nothing opens it to a site: a service of this server (the panel, the mail system, the DNS server, the database tools, or FTP, which a site’s code never needs: it writes its own files directly) that websites must not reach. The site’s code must not use it; a service of the server’s owner that a site must reach belongs on another port, which the owner can open in {file}.',
    'pnow.reach_seen.leaves_unlisted': 'This line leaves by itself 24 hours after the last refusal.',
    // S-5: the list of refused attempts nearly full.
    'pnow.reach_seen_full.title': 'The list of what websites were refused on this server is nearly full: {other} of 4096 entries',
    'pnow.reach_seen_full.body': '{value} of them are attempts of {domain}. While the list is full, what websites try is still refused, but new attempts are not listed: a site refused only then gets a line without its ports. Look at that site: open it, check its code and programs, and suspend it if it goes on. Nobody needs to empty the list: each entry leaves by itself 24 hours after its last refusal, so the list empties within 24 hours, and this line goes when it holds less than 90 % of its size.',
    // S-2: the local port range starts at or below a port of the fixed closed list ({value}: its
    // first port; {list}: those closed ports; {other}: the highest fixed closed port).
    'pnow.reach_local_range_low.title': 'This server’s local port range starts at {value}, below ports closed to websites',
    'pnow.reach_local_range_low.body': 'net.ipv4.ip_local_port_range was changed to start at {value}. Ports the kernel may hand to ordinary connections cannot be closed to websites in every state, so the services on ports {list} are closed to websites in ordinary states only. CelikPanel does not change kernel settings. The server owner sets the range to start above {other} in their own file under /etc/sysctl.d/ – the kernel’s default does: sudo sysctl -w net.ipv4.ip_local_port_range="32768 60999", and the line net.ipv4.ip_local_port_range = 32768 60999 in /etc/sysctl.d/99-local-port-range.conf keeps it after a restart. CelikPanel notices within about five and a half minutes and this line goes. Until CelikPanel wrote the table again after the range was lowered (within about five and a half minutes; after a restart, at the panel’s first step), websites’ own programs could refuse about half of the web server’s connections to them.',
    // M-3: three lines' words, moved here from "reachAdmin" and "reachLines" (nearly full) as they grew.
    'pnow.reach_syncookies_always.body': 'net.ipv4.tcp_syncookies is 2 on this server, so the table cannot tell which program answers a new TCP connection and leaves that check out: a site’s program listening on a free port that is not its own can receive what a program of this server sends first on that port (a password, a request with credentials); its answers are still refused, except toward a local client whose own port number happens to be one of that site’s ports or an entry the owner opened. Everything else in the table holds. Until CelikPanel noticed the change and wrote the table again (up to about five and a half minutes; after a restart, until the panel’s first step), programs of this server could not connect over TCP to its services on ports from 1024 up, such as the databases and the mail filters, and websites’ own programs behind the web server answered with an error. The server owner sets it back to 1, the kernel’s default: sudo sysctl -w net.ipv4.tcp_syncookies=1, and keeps it after a restart with the line net.ipv4.tcp_syncookies=1 in /etc/sysctl.d/99-tcp-syncookies.conf. CelikPanel notices within a few minutes, puts the check back by itself and this line goes.',
    'pnow.reach_wide_listen.body': 'The first ten: {list}. Programs of this server cannot connect to them there (except while net.ipv4.tcp_syncookies is 2: then such a program can receive what a program of this server sends first on those ports, as the line about SYN cookies says), but while this site holds them no new program on this server can be given one of those ports, and a program whose port it holds cannot start. Open the site and stop its programs, or suspend the site if it goes on. This line goes within five minutes after it lets them go.',
    'pnow.reach_seen.leaves': 'This line leaves by itself when the port is allowed, or 24 hours after the last refusal. A line about its program’s answers also leaves when the program stops listening on that port, if the port is one the kernel may give to ordinary connections (from 32768 by default).',
    // A Node.js site's hosting save refused because its program could not be given its port (9 Dec
    // 2026; here because "reach" has no room): the previous configuration was restored, and the
    // Agent's English sentence is not shown.
    'err.HOSTING_REACH_ENTRY': 'CelikPanel could not give the site’s program its port on this server, so the change was not saved and the previous setting remains in force. The server’s administrator sees why in Monitoring; once it is corrected there, save again.',
    'err.HOSTING_REACH_ENTRY.held': 'Port {port} is in use by another program on this server, so it was not given to the site’s program: the change was not saved and the previous setting remains in force. Choose another port (left empty, the panel picks a free one), or ask the server’s administrator to free that one; then save again.',
} as const;

export type ReachMoreScreenKey = keyof typeof enReachMoreScreens;
