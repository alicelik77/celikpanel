// SCREEN catalogue part "pgPeerProblems" (R4a fix round, 3 December 2026):
// the Problems now line of a site whose system account is a PostgreSQL role
// that can sign in without a password over the local socket, made before
// the refusal of such names (pnow.postgresql_role_account), in its three
// kinds - another customer's user (the first words), CelikPanel's own
// database account (_engine) and a role CelikPanel has no record of
// (_unrecorded). Moved out of "pgPeerNames" so neither part's budget is
// raised.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "pgPeerProblems" ekran parçası: bu denetimden önce oluşmuş site hesabı ve
// PostgreSQL kullanıcısı çiftinin Şu anki sorunlar satırı, üç türüyle.

export const enPgPeerProblemsScreens = {
    'pnow.source.database_roles': 'PostgreSQL users and site accounts',
    'pnow.postgresql_role_account.title': 'The site {domain} can sign in as another customer’s PostgreSQL user',
    'pnow.postgresql_role_account.body': '{domain} runs as the system account {other}, and {other} is also the name of a PostgreSQL user of another subscription. PostgreSQL lets a system account sign in over the local socket as the user of the same name without a password, so the site’s programs can read and change that user’s databases. Nothing was changed. The server’s administrator decides which of the two leaves; normally it is the one made later. To move the site: take a backup of it, remove it, and add it again under another name. To move the database user: on the Databases page of the domain that has it, add another user to that database, switch the application to the new user, then remove the old user; never remove a database user an application still signs in with. This line goes away at the next hourly check after either is gone.',
    'pnow.postgresql_role_account.action': 'Open Databases',
    'pnow.postgresql_role_account.title_engine': 'The site {domain} can sign in as CelikPanel’s own PostgreSQL account',
    'pnow.postgresql_role_account.body_engine': '{domain} runs as the system account {other}, which is CelikPanel’s own PostgreSQL account. PostgreSQL lets a system account sign in over the local socket as the user of the same name without a password, and this account can make and change database users. Nothing was changed. The server’s administrator acts, and the site is what must leave: take a backup of it, remove it, and add it again under another name. This line goes away at the next hourly check after the site is gone.',
    'pnow.postgresql_role_account.title_unrecorded': 'The site {domain} can sign in as a PostgreSQL user CelikPanel has no record of',
    'pnow.postgresql_role_account.body_unrecorded': '{domain} runs as the system account {other}, and this server’s PostgreSQL has a user of that name. PostgreSQL lets the site’s programs sign in as that user over the local socket without a password. CelikPanel has no record of this database user on this server’s own PostgreSQL: it was made on the server, was left behind by an earlier removal, or belongs to a PostgreSQL registered in CelikPanel under another address of this server. Find out which before removing anything; a database user an application still signs in with is never removed first. Nothing was changed. The server’s administrator acts: take a backup of the site, remove it, and add it again under another name; or, when that PostgreSQL user is not needed, the server’s owner removes it on the server. If the owner made it on purpose for this site, it may stay. This line goes away at the next hourly check after either is gone.',
    'pnow.postgresql_role_account.action_domains': 'Open Domains',
} as const;

export type PgPeerProblemsScreenKey = keyof typeof enPgPeerProblemsScreens;
