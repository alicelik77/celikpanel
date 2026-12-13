// The Applications section's own words (14 Dec 2026, the applications lane's
// small last round): what an application's card says of a requirement the
// server answered with a fixed code (the database and the disk), and what a
// removal says when the application's database could not be removed. They
// ship with the section's own chunk (../appsWords.ts), never in the screen
// part every screen fetches: the "appCatalog" part has no room for them.
//
// Uygulamalar bölümünün kendi metni: kartın gereksinim satırları ve
// veritabanı kaldırılamayan kaldırma; bölümün kendi paketiyle gelir.

export const enAppsWords = {
    'appsw.db.notOffered': 'Databases are not part of this subscription, and this application needs one. Ask {grantor} to include them.',
    'appsw.db.notOffered.you': 'Databases are not part of this subscription, and this application needs one. You include them for this customer on the Users page.',
    'appsw.db.limit': 'This subscription’s database limit is reached, and this application needs a database of its own. Delete a database that is no longer used, or ask your provider for a larger plan.',
    'appsw.db.limit.administrator': 'This subscription’s database limit is reached, and this application needs a database of its own. Delete a database that is no longer used, or give the subscription a larger plan.',
    'appsw.disk.subscription': 'This subscription does not have enough disk space left for this application. Free some space, or ask your provider for a larger plan.',
    'appsw.disk.subscription.administrator': 'This subscription does not have enough disk space left for this application. Free some space, or give the subscription a larger plan.',
    'appsw.disk.server': 'The server has no room for this application. The server’s administrator can free room.',
    'appsw.disk.server.administrator': 'The server has {free} MB free where sites live, and this application needs about {needed} MB. Free room on the server, then install.',
    'appsw.unmet': 'This site does not meet one of this application’s requirements. Ask your provider which one.',
    'appsw.unmet.administrator': 'This site does not meet one of this application’s requirements, and the server did not say which.',
    'appsw.removedDatabaseKept': '{name} was removed, but its database {database} could not be removed. Remove it under Databases.',
    'appsw.removedDatabaseKept.unnamed': '{name} was removed, but its database could not be removed. Remove it under Databases.',
} as const;

export type AppsWordKey = keyof typeof enAppsWords;
