// SCREEN catalogue part "pgMoveOwner" (security, 5 December 2026,
// candidate alpha.158): a PostgreSQL database moved to another cluster is
// counted, copied and loaded as its own user, never as PostgreSQL's
// administrator. These are that move's refusals (pgc.refused.*: the reason,
// that nothing was changed, who acts next), the line of a record that names
// no database user, and what the proof says was not carried. Moved out of
// "databaseClusters" so no part's budget is raised.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "pgMoveOwner" ekran parçası: başka kümeye taşınan PostgreSQL veritabanı
// kendi kullanıcısıyla sayılır ve yüklenir; bu taşımanın ret metinleri.

export const enPgMoveOwnerScreens = {
    'pgc.move.noUser': 'CelikPanel’s record of {database} names no database user, so it cannot copy and count it as its own user. Add a user with a password to the database in the panel (Databases), then copy it; or you, the server’s administrator, move it on the server yourself.',
    'pgc.proof.rightsLeft': '{objects} objects of the database had rights other than PostgreSQL’s defaults (for: {users}). The copy belongs to the database’s owner with PostgreSQL’s default rights, so those rights are not on the copy. Before you switch, grant them again on the copy if your application needs them.',
    'pgc.proof.settingsLeft': 'These settings of the database were not copied, because they are the database’s own settings and not its content. You, the server’s administrator, may run them on the copy:',
    'pgc.refused.OWNER_ACCOUNT': 'CelikPanel holds no user with a working stored password for {database}, so it does not copy, count or remove it as PostgreSQL’s administrator; nothing was changed. Set the password of the database’s user in the panel (Databases), then try again; or you, the server’s administrator, do this step on the server yourself.',
    'pgc.refused.OWNER_IS_ADMINISTRATOR': '{user}, the user of {database}, is an administrator role of PostgreSQL, so CelikPanel does not copy or count the database as it; nothing was changed. You, the server’s administrator, move this database on the server yourself, or make an ordinary user its owner first.',
    'pgc.refused.OWNER_NOT_OWNER': 'The user {user} that CelikPanel holds for {database} is not the database’s owner ({owner}), so it could not copy or count every table; nothing was changed. You, the server’s administrator, move this database on the server yourself.',
    'pgc.refused.FOREIGN_OWNED_OBJECTS': '{database} holds objects that belong to another user than its owner {owner}: {names}. As {owner}, CelikPanel could neither count nor copy them, so nothing was changed. You, the server’s administrator, give them to {owner} or move the database on the server yourself.',
    'pgc.refused.FORCED_ROW_SECURITY': 'In {database}, row level security applies to the owner too on these tables: {names}. Counted as the owner, their rows could not all be seen, so nothing was changed. The database’s owner turns that off for the move and on again afterwards; or you, the server’s administrator, move the database on the server yourself.',
    'pgc.refused.EXTENSION_MISSING': '{database} uses extensions that are not installed for PostgreSQL on {to}: {names}. Nothing was changed. You, the server’s administrator, install the package that provides each for that PostgreSQL version, then copy again.',
    'pgc.refused.EXTENSION_UNTRUSTED': '{database} uses extensions that PostgreSQL lets only its administrator create: {names}. CelikPanel loads the copy as the database’s own user {user}, who may not create them, so nothing was changed. You, the server’s administrator, move this database on the server yourself.',
} as const;

export type PgMoveOwnerScreenKey = keyof typeof enPgMoveOwnerScreens;
