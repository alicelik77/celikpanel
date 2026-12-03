// SCREEN catalogue part "reachAdmin" (R4a second fix round, 3 Dec 2026): the
// reach table's Problems now lines for the administrator that the second
// boundary review added - this server's own settings the table depends on -
// and the refusal of a new website whose account could not be limited
// (err.REACH_SITE_REFUSED: whoever adds a site may read it, so it names no
// path, table or command). A new part beside "reach" and "reachLines", so no
// existing part's budget is raised.
//
// EKRAN katalogu parçası "reachAdmin": erişim tablosunun ikinci sınır
// incelemesinden sonra eklenen, yalnız yöneticinin okuduğu satırları.

export const enReachAdminScreens = {
    'pnow.reach_syncookies_always.title': 'The reach table leaves one check out: this server answers every connection with a SYN cookie',
    'pnow.reach_syncookies_always.body': 'net.ipv4.tcp_syncookies is 2 on this server, so the table cannot tell which program answers a new TCP connection and leaves that check out: a site’s program listening on a free port that is not its own can answer other programs on this server. Everything else in the table holds. The server owner sets it back to 1, the kernel’s default: sudo sysctl -w net.ipv4.tcp_syncookies=1, and keeps it after a restart with the line net.ipv4.tcp_syncookies=1 in /etc/sysctl.d/99-tcp-syncookies.conf. CelikPanel notices within a few minutes, puts the check back by itself and this line goes.',
    'err.REACH_SITE_REFUSED': 'The new website was not created: CelikPanel could not put its account inside the limits every website on this server runs in. Try again in a minute; if it is refused again, the server’s administrator finds why in the agent’s journal on the server.',
} as const;

export type ReachAdminScreenKey = keyof typeof enReachAdminScreens;
