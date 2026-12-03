// SCREEN catalogue part "reachMore" (R4a fifth fix round, 3 Dec 2026): the
// reach table's Problems now lines the fifth fix round added - a site refused
// while the list of refused attempts was full, that list nearly full, and a
// fixed closed port inside the kernel's local port range. A new part beside
// "reach", "reachLines" and "reachAdmin", so no existing part's budget is
// raised.
//
// EKRAN katalogu parçası "reachMore": erişim tablosunun beşinci düzeltme
// turunda eklenen satırları.

export const enReachMoreScreens = {
    // S-5: refused while the list of refused attempts was full.
    'pnow.reach_seen.title_unlisted': 'The code of {domain} was refused on this server; its ports are not listed',
    'pnow.reach_seen.unlisted': 'Attempts of this site were refused; their ports are not listed because the list of refused attempts was full. The administrator looks at the site’s code and programs, and suspends the site if it goes on.',
    'pnow.reach_seen.leaves_unlisted': 'This line leaves by itself 24 hours after the last refusal.',
    // S-5: the list of refused attempts nearly full.
    'pnow.reach_seen_full.title': 'The list of what websites were refused on this server is nearly full: {other} of 4096 entries',
    'pnow.reach_seen_full.body': '{value} of them are attempts of {domain}. While the list is full, what websites try is still refused, but new attempts are not listed: a site refused only then gets a line without its ports. Look at that site: open it, check its code and programs, and suspend it if it goes on. Nobody needs to empty the list: each entry leaves by itself 24 hours after its last refusal, so the list empties within 24 hours, and this line goes when it holds less than 90 % of its size.',
    // S-2: the local port range starts at or below a port of the fixed closed list ({value}: its
    // first port; {list}: those closed ports; {other}: the highest fixed closed port).
    'pnow.reach_local_range_low.title': 'This server’s local port range starts at {value}, below ports closed to websites',
    'pnow.reach_local_range_low.body': 'net.ipv4.ip_local_port_range was changed to start at {value}. Ports the kernel may hand to ordinary connections cannot be closed to websites in every state, so the services on ports {list} are closed to websites in ordinary states only. CelikPanel does not change kernel settings. The server owner sets the range to start above {other} in their own file under /etc/sysctl.d/ – the kernel’s default does: sudo sysctl -w net.ipv4.ip_local_port_range="32768 60999", and the line net.ipv4.ip_local_port_range = 32768 60999 in /etc/sysctl.d/99-local-port-range.conf keeps it after a restart. CelikPanel notices within about five and a half minutes and this line goes.',
} as const;

export type ReachMoreScreenKey = keyof typeof enReachMoreScreens;
