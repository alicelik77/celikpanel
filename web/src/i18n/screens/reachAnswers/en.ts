// SCREEN catalogue part "reachAnswers" (R4a fix round 9, 10 Dec 2026): the answers that round's
// re-check and the lab asked for - a Node.js program's move to its site's own account that could
// not be put back, the reach table loaded without the panel's record of it, the shared cache's
// refused line, the administrator's held port naming its holder, and every refusal of a Node.js
// site's environment in the reader's language. A new part beside "reach", "reachLines",
// "reachAdmin", "reachMore" and "reachWords" (the last two have no room), so no existing part's
// budget is raised.
//
// EKRAN katalogu parçası "reachAnswers": erişim tablosunun dokuzuncu düzeltme turunda eklenen
// yanıtları.

export const enReachAnswersScreens = {
    // Run under the site's own user: the move failed and putting it back did not complete.
    'life.app.notRestored': 'It did not work, and putting it back did not complete, so the application may not be running now. The server’s administrator sees why in the Audit log and puts the site right; then try again.',
    // Problems now: the table is loaded and limits websites, but the panel has no record of it.
    'pnow.reach_not_installed.title_loaded': 'The reach table limits websites on this server, but CelikPanel has no record of it',
    'pnow.reach_not_installed.body_loaded': 'CelikPanel’s reach table is loaded on this server and limits websites, but the panel has no record that it put it in place (the step that does so was cut short). Press Try again: it writes the record. If that fails, this line says why.',
    'pnow.reach_not_installed.body_loaded_why': 'CelikPanel’s reach table is loaded on this server and limits websites, but the panel could not record that it is in place: {domain}. Press Try again once that is corrected: it writes the record.',
    // A refused line of the shared cache (Redis 6379, Memcached 11211), and a dropped line's ending.
    'pnow.reach_seen.kind_closed_cache': 'Port {port} is this server’s shared cache (Redis or Memcached), closed to websites on purpose: every site let in there can read and change what the others keep. Only the server’s owner can open it to a site, with an entry for that site’s account in {file}.',
    'pnow.reach_seen.leaves_dropped': 'This line leaves by itself when the port is allowed, or 24 hours after the last refusal. A line about its program’s answers also leaves when the program stops listening on that port, if the port is one the kernel may give to ordinary connections (from 32768 by default).',
    // The administrator's held port: who holds it, by the kind the server names.
    'err.APP_REACH_ENTRY.held_admin': 'Port {port} is in use on this server by {holder}, so it was not given to this program and nothing was changed. Free that port on the server (sudo ss -ltnp shows what listens on it); then start the program again.',
    'err.HOSTING_REACH_ENTRY.held_admin': 'Port {port} is in use on this server by {holder}, so it was not given to the site’s program: the change was not saved and the previous setting remains in force. Free that port on the server (sudo ss -ltnp shows what listens on it); then save again.',
    'reach.holder.root': 'the system administrator’s account (root)',
    'reach.holder.service': 'a system service',
    'reach.holder.site': 'another website’s program',
    'reach.holder.account': 'another account’s program',
    // An AI or automation app's failed operation whose reason has no sentence of its own: a person
    // who is not the administrator no longer reads the server's English.
    'svcapps.op.askAdmin': 'The server’s administrator sees why on this page; ask them, and try again once it is put right.',
    // A Node.js site's environment: every refusal of the route by its reason.
    'err.NODE_ENV_REFUSED.not_node': 'This site is not a Node.js site, so it has no application environment. Nothing was changed.',
    'err.NODE_ENV_REFUSED.no_site': 'This site was not found; it may have been removed. Nothing was changed. Open the list of domains again.',
    'err.NODE_ENV_REFUSED.invalid_request': 'The values could not be read from this page, so nothing was changed. Reload the page and save again.',
    'err.NODE_ENV_REFUSED.env_too_many': 'At most {max} values can be set, so nothing was changed. Remove some and save again.',
    'err.NODE_ENV_REFUSED.env_name': 'The name {name} cannot be used: a name is capital letters, digits and _, starts with a letter and has at most 64 characters. Nothing was changed. Correct it and save again.',
    'err.NODE_ENV_REFUSED.env_reserved': 'The name {name} is set by CelikPanel or changes how the program is loaded, so it cannot be set here. Nothing was changed. Remove it and save again.',
    'err.NODE_ENV_REFUSED.env_twice': 'The name {name} is given twice; nothing was changed. Remove one and save again.',
    'err.NODE_ENV_REFUSED.env_secret_new': 'The secret {name} needs a value the first time it is saved. Nothing was changed. Enter its value and save again.',
    'err.NODE_ENV_REFUSED.env_secret_short': 'The secret {name} is shorter than {min} characters; a shorter one could not be hidden in the logs. Nothing was changed. Enter a longer value and save again.',
    'err.NODE_ENV_REFUSED.env_value': 'The value of {name} must be one line of text, 1 to 4096 characters. Nothing was changed. Correct it and save again.',
    'err.NODE_ENV_REFUSED.env_values': 'One of the values cannot be used, so nothing was changed. Check the names and values and save again.',
    'err.NODE_ENV_REFUSED.agent_unreachable': 'The server did not answer, so it is not known whether the values were saved. They are read again: enter them again only if they are missing.',
    'err.NODE_ENV_REFUSED.build_mismatch': 'The panel and its agent on this server are not the same version, so nothing was changed. The server’s administrator finishes the panel’s update; then save again.',
    'err.NODE_ENV_REFUSED.env_file': 'The application’s environment file on the server could not be read or written, so it is not known whether the values were saved. The server’s administrator checks that file; then save again.',
    'err.NODE_ENV_REFUSED.env_edited': 'The application’s environment file on the server has values that were not set here (they were added on the server itself), so nothing was changed. The server’s administrator adds them here to keep them, or removes them from that file; then save again.',
} as const;

export type ReachAnswersScreenKey = keyof typeof enReachAnswersScreens;
