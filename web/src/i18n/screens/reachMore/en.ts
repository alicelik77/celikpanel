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
} as const;

export type ReachMoreScreenKey = keyof typeof enReachMoreScreens;
