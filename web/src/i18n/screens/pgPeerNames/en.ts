// SCREEN catalogue part "pgPeerNames" (R4a, 3 December 2026): PostgreSQL
// lets a system account sign in over the local socket as the database user
// of the same name without a password, so a site's account and a database
// user never share a name. The refusal of a site whose account is a database
// user's name, or whose check could not be made or is waiting for a user of
// that name being made (err.HOSTNAME_NOT_AVAILABLE.*: a customer reads the
// same words whoever holds the name; only the administrator reads why), and
// the refusal of a database user named like a system account or like a site
// being added (err.DATABASE_USER_NAME_*). Second review B1: the refusal of
// a site whose account is the name of CelikPanel's own PostgreSQL account
// (err.HOSTNAME_NOT_AVAILABLE.account_kept), and the line of the PostgreSQL
// account card while a system account has that name
// (err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.*). The Problems now line of such a
// pair made before this check is the part "pgPeerProblems" (moved there in
// the fix round, so neither part's budget is raised). A new part, as
// "nameRule" and "problemsNow" have no room.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "pgPeerNames" ekran parçası: site hesabı ile veritabanı kullanıcısının aynı
// adı taşımasının retleri.

export const enPgPeerNamesScreens = {
    'err.HOSTNAME_NOT_AVAILABLE.database_role': 'A site of {name} would run as the system account {account}, and {where} has a PostgreSQL user of that name. PostgreSQL lets a system account sign in over the local socket as the database user of the same name without a password, so the site could use that user’s databases. Nothing was changed. Choose another name for the site.',
    'err.HOSTNAME_NOT_AVAILABLE.database_role_domain': 'A site of {name} would run as the system account {account}, and {where} has a PostgreSQL user of that name, which belongs to the domain {owner}. PostgreSQL lets a system account sign in over the local socket as the database user of the same name without a password, so the site could use that user’s databases. Nothing was changed. Choose another name for the site.',
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread': '{name} cannot be added just now: CelikPanel could not check its name against this server’s database users. Nothing was changed. Try again in a few minutes; if it keeps happening, ask the server’s administrator.',
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin': '{name} cannot be added just now: CelikPanel could not read this server’s PostgreSQL users to check that the system account {account} is not the name of one ({why}). Nothing was changed. If that was a passing fault, try again in a few minutes. Otherwise the server’s administrator acts: start that PostgreSQL (Components), or, if it is a cluster that is no longer used, remove it with Archive and remove under PostgreSQL clusters; then add the site again.',
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy': '{name} cannot be added just now: its name could not be checked at this moment. Nothing was changed. Try again in a moment; if it keeps happening, ask the server’s administrator.',
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy_admin': '{name} cannot be added just now: a PostgreSQL user named {account}, the system account a site of {name} would get, is being made on this server at this moment. Nothing was changed. Try again in a moment: if that user is made, this name is refused for a site; if not, the site can be added.',
    'err.HOSTNAME_NOT_AVAILABLE.account_kept': 'A site of {name} would run as the system account {account}, and that name is kept for CelikPanel’s own PostgreSQL account: PostgreSQL would let the site sign in as that account over the local socket without a password. Nothing was changed. Choose another name for the site.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.site': '{account}, the name of CelikPanel’s own PostgreSQL account, is the system account of the site {domain}. PostgreSQL would let that site sign in as the account over the local socket without a password, so CelikPanel does not make or change that account. Hosted databases and sites keep running; only CelikPanel’s management of this PostgreSQL waits.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN': '{account}, the name of CelikPanel’s own PostgreSQL account, is a system account of this server that is not a site’s. PostgreSQL would let whatever runs as it sign in as the account over the local socket without a password, so CelikPanel does not make or change that account. Hosted databases and sites keep running; only CelikPanel’s management of this PostgreSQL waits.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next_site': 'Take a backup of {domain}, remove it, and add it again under another name.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next': 'The server’s owner removes that system account on the server or gives it another name.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.then': 'Then press “Open CelikPanel’s account”.',
    'err.DATABASE_USER_NAME_BUSY':'The name {name} could not be checked for a database user just now. Nothing was changed. Try again in a moment.',
    'err.DATABASE_USER_NAME_BUSY.site_account': 'A site whose system account is {name} is being added on this server at this moment, so the database user was not made. Nothing was changed. Try again in a moment: once that site exists the name is refused for a database user; if the site is not added, the name can be used.',
    'err.DATABASE_USER_NAME_RESERVED': 'The name {name} cannot be used for a database user on this server. Choose another name; nothing was changed.',
    'err.DATABASE_USER_NAME_RESERVED.system_account': '{name} is also the name of a system account on this server (a site’s account or the system’s own). PostgreSQL lets that account sign in as the database user of the same name without a password, so the name is refused. Choose another name; nothing was changed.',
} as const;

export type PgPeerNamesScreenKey = keyof typeof enPgPeerNamesScreens;
