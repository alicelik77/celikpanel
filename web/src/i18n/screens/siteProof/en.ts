// SCREEN catalogue part "siteProof" (14 December 2026, D-053's last fix
// round, docs/TENANT-ISOLATION.md 3b): a step of a site that was not done
// because the site's folder could not be confirmed as this site's own, or
// because the site was deleted or its name went to another site while the
// step waited. A customer's and a reseller's sentences say that the provider
// acts; the administrator's name the folder and the next action. A part of
// its own, since "errors" and "sites" are at their budgets; no part's budget
// is raised.
//
// "siteProof" ekran parçası: sitenin klasörü bu sitenin olarak doğrulanamadığı
// ya da adım beklerken site silindiği veya adı başka bir siteye geçtiği için
// yapılmayan adımlar.

export const enSiteProofScreens = {
    'err.SITE_NOT_PROVED': 'This was not done, and nothing was read or written: the site’s files on the server could not be confirmed as this site’s own. Read the page again; if it stays, ask your provider.',
    'err.SITE_NOT_PROVED.absent_admin': 'Nothing was read or written: the folder of {name} ({folder}) is missing on this server. Delete the site and add it again, then restore its backup if it has one.',
    'err.SITE_NOT_PROVED.no_mark_admin': 'Nothing was read or written: the folder {folder} does not carry CelikPanel’s mark of this site (it was made or replaced outside CelikPanel). Check it on the server; to start again, move it aside, delete the site and add it again, then put its files back.',
    'err.SITE_NOT_PROVED.other_site_admin': 'Nothing was read or written: the folder {folder} belongs to an earlier site named {name}. Move it aside on the server, then delete this site and add it again.',
    'err.SITE_NOT_PROVED.unreadable_admin': 'Nothing was read or written: CelikPanel could not read the mark of the folder {folder}. Check the folder and its file system on the server, then try again.',
    'err.SITE_NOT_PROVED.incomplete_admin': 'Nothing was read or written: the request did not name the site {name} completely. This is a fault in CelikPanel: try again; if it stays, report it.',
    'err.SITE_CHANGED': 'This was not done, and nothing was changed: while it waited, the site was deleted or its name went to another site. Read the page again to see the site as it is now.',
    'err.WORDPRESS_SITE_CHANGED': 'Nothing was changed: while the operation waited for its turn, the site was deleted or its name went to another site. Read the page again to see the site as it is now.',
    'err.RUNTIME_APP.site_not_proved': 'Nothing was changed: the site’s files on the server could not be confirmed as this site’s own. Read the page again; if it stays, the server’s administrator checks the site’s folder.',
    'err.SERVICE_APP.site_not_proved': 'Nothing was changed: the site’s files on the server could not be confirmed as this site’s own. Read the page again; if it stays, the server’s administrator checks the site’s folder.',
    'dashboard.audit.action.wordpress.update.site_changed': 'a failed WordPress update was not put back from its backup, because the site was deleted or its name went to another site meanwhile',
    // A start folder's temporary folder too large to count (S2), on the plan card.
    'myPlan.diskAccessTooLarge': 'The temporary folder of the command-line access of {sites} holds too many files to count, so uploads are restricted until you delete what you do not need there; the next measurement then decides.',
    // A removal that could not finish yet (S1): sign-in is closed already.
    'fileAccess.warn.root_left': 'Sign-in is closed as you asked. Some files the access left on the server could not be removed yet; your provider finishes this. Saving again goes on with it.',
    'adminNext.access.rootLeft': 'Sign-in for {account} is closed as asked, but its access folder {folder} could not be removed yet: something of the account still runs in it or keeps changing it, or it holds more files than one pass removes. End what still runs for the account on the server (sudo loginctl terminate-user {account}), then save again: the removal goes on from where it stopped.',
} as const;

export type SiteProofScreenKey = keyof typeof enSiteProofScreens;
