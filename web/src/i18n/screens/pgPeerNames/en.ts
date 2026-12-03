// SCREEN catalogue part "pgPeerNames" (R4a, 3 December 2026): PostgreSQL
// lets a system account sign in over the local socket as the database user
// of the same name without a password, so a site's account and a database
// user never share a name. The refusal of a site whose account is a database
// user's name, or whose check could not be made (err.HOSTNAME_NOT_AVAILABLE.*:
// a customer reads the same words whoever holds the name; only the
// administrator reads why), the refusal of a database user named like a
// system account (err.DATABASE_USER_NAME_RESERVED) and the Problems now line
// of such a pair made before this check (pnow.postgresql_role_account). A new
// part, as "nameRule" and "problemsNow" have no room.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "pgPeerNames" ekran parçası: site hesabı ile veritabanı kullanıcısının aynı
// adı taşımasının retleri ve bu denetimden önce oluşmuş çiftin satırı.

export const enPgPeerNamesScreens = {
    'err.HOSTNAME_NOT_AVAILABLE.database_role': 'A site of {name} would run as the system account {account}, and {where} has a database user of that name. PostgreSQL lets a system account sign in as the database user of the same name without a password, so the site could use that user’s databases. Nothing was changed. Choose another name, or first remove that database user (the Databases page of the domain that has it).',
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread': '{name} cannot be added just now: CelikPanel could not check its name against this server’s database users. Nothing was changed. Try again in a few minutes; if it keeps happening, ask the server’s administrator.',
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin': '{name} cannot be added just now: CelikPanel could not read this server’s PostgreSQL users to check that the system account {account} is not the name of one ({why}). Nothing was changed. Make sure PostgreSQL runs (Components), then try again.',
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy': '{name} cannot be added just now: its name could not be checked at this moment. Nothing was changed. Try again in a moment; if it keeps happening, ask the server’s administrator.',
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy_admin': '{name} cannot be added just now: a PostgreSQL user named {account}, the system account a site of {name} would get, is being made on this server at this moment. Nothing was changed. Try again in a moment: if that user is made, this name is refused for a site; if not, the site can be added.',
    'err.DATABASE_USER_NAME_BUSY': 'The name {name} could not be checked for a database user just now. Nothing was changed. Try again in a moment.',
    'err.DATABASE_USER_NAME_BUSY.site_account': 'A site whose system account is {name} is being added on this server at this moment, so the database user was not made. Nothing was changed. Try again in a moment: once that site exists the name is refused for a database user; if the site is not added, the name can be used.',
    'err.DATABASE_USER_NAME_RESERVED':'The name {name} cannot be used for a database user on this server. Choose another name; nothing was changed.',
    'err.DATABASE_USER_NAME_RESERVED.system_account': '{name} is also the name of a system account on this server (a site’s account or the system’s own). PostgreSQL lets that account sign in as the database user of the same name without a password, so the name is refused. Choose another name; nothing was changed.',
    'pnow.source.database_roles': 'PostgreSQL users and site accounts',
    'pnow.postgresql_role_account.title': 'The site {domain} can sign in as another customer’s PostgreSQL user',
    'pnow.postgresql_role_account.body': '{domain} runs as the system account {other}, and {other} is also the name of a PostgreSQL user of another subscription. PostgreSQL lets a system account sign in over the local socket as the user of the same name without a password, so the site’s programs can read and change that user’s databases. Nothing was changed. Remove that database user (the Databases page of the domain that has it, after moving its data), or remove {domain} if it was added to reach it. This line goes away at the next hourly check.',
    'pnow.postgresql_role_account.action': 'Open Databases',
    'pnow.postgresql_role_account.title_engine': 'The site {domain} can sign in as CelikPanel’s own PostgreSQL account',
    'pnow.postgresql_role_account.body_engine': '{domain} runs as the system account {other}, which is CelikPanel’s own PostgreSQL account. PostgreSQL lets a system account sign in over the local socket as the user of the same name without a password, and this account can make and change database users. Nothing was changed. The server’s administrator acts, and the site is what must leave: take a backup of it, remove it, and add it again under another name. This line goes away at the next hourly check after the site is gone.',
    'pnow.postgresql_role_account.title_unrecorded': 'The site {domain} can sign in as a PostgreSQL user that was not made through CelikPanel',
    'pnow.postgresql_role_account.body_unrecorded': '{domain} runs as the system account {other}, and this server’s PostgreSQL has a user of that name that was not made through CelikPanel (made on the server, or left from an earlier removal). PostgreSQL lets the site’s programs sign in as that user over the local socket without a password. Nothing was changed. The server’s administrator acts: take a backup of the site, remove it, and add it again under another name; or, when that PostgreSQL user is not needed, the server’s owner removes it on the server. If the owner made it on purpose for this site, it may stay. This line goes away at the next hourly check after either is gone.',
    'pnow.postgresql_role_account.action_site': 'Open the site',
} as const;

export type PgPeerNamesScreenKey = keyof typeof enPgPeerNamesScreens;
