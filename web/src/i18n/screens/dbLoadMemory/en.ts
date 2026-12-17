// SCREEN catalogue part "dbLoadMemory" (17 December 2026): a database load the site's own memory
// limit stopped. The Agent proves it only for a MariaDB load whose client was killed while the
// site's slice counted its own limit reached (cmd/agent/database_client_memory.go); the Panel
// answers DB_IMPORT_SITE_MEMORY (an import from the database tools, put back from the safety copy)
// or BACKUP_RESTORE_SITE_MEMORY (a restore, the safety copy loaded back), with what a customer or
// reseller reads and the administrator's sentence (reason "admin"). A part of its own, since
// "errors", "siteStep" and "siteToolSteps" are at or near their budgets; no existing part's
// budget is raised.
//
// EKRAN katalogu parçası "dbLoadMemory": sitenin bellek sınırının durdurduğu veritabanı yüklemesi.

export const enDbLoadMemoryScreens = {
    'err.DB_IMPORT_SITE_MEMORY': 'The file was not loaded: loading it was stopped because the site reached its memory limit (a very large statement in the file is the usual reason; the site’s own programs share that limit). The database was put back from the safety copy taken just before, so it is as it was. Who acts: your provider, who sets this site’s limits. Next: ask them to raise the site’s memory limit, or split the file into smaller statements; then start the import again (the file is loaded from the beginning).',
    'err.DB_IMPORT_SITE_MEMORY.admin': 'The file was not loaded: loading it was stopped because the site reached its memory limit (a very large statement in the file is the usual reason; the site’s own programs share that limit). The database was put back from the safety copy taken just before, so it is as it was. Who acts: you, the administrator. Next: raise the memory limit on the site’s page or in its plan, or split the file into smaller statements; then start the import again (the file is loaded from the beginning).',
    'err.BACKUP_RESTORE_SITE_MEMORY': 'The backup was not restored: loading its database was stopped because the site reached its memory limit (the site’s own programs share that limit). The safety copy taken just before the restore was loaded back into the database. Who acts: your provider, who sets this site’s limits. Next: ask them to raise the site’s memory limit, then restore this backup again.',
    'err.BACKUP_RESTORE_SITE_MEMORY.admin': 'The backup was not restored: loading its database was stopped because the site reached its memory limit (the site’s own programs share that limit). The safety copy taken just before the restore was loaded back into the database. Who acts: you, the administrator. Next: raise the memory limit on the site’s page or in its plan, then restore this backup again.',
} as const;

export type DbLoadMemoryScreenKey = keyof typeof enDbLoadMemoryScreens;
