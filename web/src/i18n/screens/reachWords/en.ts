// SCREEN catalogue part "reachWords" (R4a fix round 7, 9 Dec 2026): words of
// the reach table that the seventh fix round moved or added - the Programs
// tab's risk sentence about this server's own services and its refusal when
// no inside port is free (out of "runtimeApps", which had no room), the
// Problems now line of a server
// without nftables (and, fix round 8, of a table not in place with no error
// known), and a Node.js program's move to its site's own account
// refused because it could not be given its port. A new part beside "reach",
// "reachLines", "reachAdmin" and "reachMore", so no existing part's budget is
// raised.
//
// EKRAN katalogu parçası "reachWords": erişim tablosunun yedinci düzeltme
// turunda taşınan ya da eklenen sözleri.

export const enReachWordsScreens = {
    // The Programs tab's risk summary (moved from "runtimeApps"): a person who is not the administrator
    // has no Problems now, so the clause says who sees it there.
    'runtime.risk.inside_services': 'Open connections to services on this server itself: the web server, the databases, the mail sign-in ports, DNS, the site’s own programs, what the server’s owner has opened and local sockets its account may open, each asking for its own sign-in where it has one. While websites are not yet limited in what they may reach on this server (the server’s administrator sees this in Problems now), also everything else that listens there, other sites’ programs and CelikPanel’s own port included',
    // The Programs tab's refusal when no inside port is free (moved from "runtimeApps" with the
    // sentence above): the person who reads it may not be the one who sees Problems now.
    'err.RUNTIME_APP.port_taken': 'Nothing was changed: no inside port is free for programs on this server. The server’s administrator removes unused programs, and sees in Problems now any site whose programs hold ports that are not theirs.',
    // Review 8A M1: no nft program on this server (the Agent's "unsupported"). The step answered, so
    // nothing puts the table in place by itself until Try again or the panel's next start.
    'pnow.reach_unsupported.title': 'Websites are not limited in what they may reach on this server: nftables is not installed',
    'pnow.reach_unsupported.body': 'This server has no nftables (its nft program), so CelikPanel cannot put its reach table in place, and websites can reach everything that listens on this server, other sites’ programs included. Websites keep working. The server’s owner installs the distribution’s nftables package (Debian and Ubuntu: sudo apt install nftables; Arch: sudo pacman -S nftables). Then press Try again here: CelikPanel puts the table in place at once. Nothing else does it before the panel’s next start (sudo systemctl restart celikpanel-panel), a few minutes after which the table is put in place. Once nftables is installed, within about five minutes this line gives way to one that says the table is not in place, with Try again, until it is.',
    'pnow.reach_unsupported.action': 'Try again',
    // Fix round 8: after the step after the start has ended, the table is not in place and no error of an
    // attempt is known (nftables installed after the step, or nothing loaded since).
    'pnow.reach_not_in_place.title': 'Websites are not limited in what they may reach on this server: the reach table is not in place',
    'pnow.reach_not_in_place.body': 'CelikPanel’s reach table is not in place on this server, so websites can reach everything that listens here, other sites’ programs included. Websites keep working. Nothing puts it in place by itself before the panel’s next start. Press Try again; if it does not help, the agent’s journal says why (sudo journalctl -u celikpanel-agent | grep "site reach").',
    'pnow.reach_not_in_place.action': 'Try again',
    // Round 6's finding: the move of an earlier Node.js program to its site's own account, refused
    // because CelikPanel could not give the program its port; the move was put back.
    'life.app.reach': 'It did not work: CelikPanel could not give the program its port on this server, so it was put back and runs as the shared web user again. The server’s administrator sees why in Problems now; once it is corrected there, move it again.',
} as const;

export type ReachWordsScreenKey = keyof typeof enReachWordsScreens;
