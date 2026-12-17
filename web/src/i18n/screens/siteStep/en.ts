// SCREEN catalogue part "siteStep" (R4c6, 17 December 2026): a step the panel was to run with a
// site's account that the server refused to start (the run-as-site step found something missing
// that the site's protection needs, so nothing was run). The code SITE_STEP_REFUSED: what a
// customer or reseller reads, and the administrator's sentence around the server's whole line
// ({line}, the server's own words); the same refusal inside a new PHP site, a runtime or service
// application's step, and a cPanel import's database. A part of its own, so no existing part's
// budget is raised.
//
// EKRAN katalogu parçası "siteStep": sunucunun sitenin hesabıyla başlatmayı reddettiği adım.

export const enSiteStepScreens = {
    'err.SITE_STEP_REFUSED': 'This was not done, and nothing was run with the site’s account: the server is missing something CelikPanel needs to run it inside the site’s protection. Who acts: the server’s administrator (your provider). Next: ask them to correct it, then start this again. Websites that run keep running.',
    'err.SITE_STEP_REFUSED.admin': 'This was not done, and nothing was run with the site’s account: the server refused to start the step inside the site’s protection. The server says: {line} Who acts: you, the server’s administrator. Next: correct on the server what that line names, then start this again. Websites that run keep running.',
    'err.SITE_PHP_SERVICE_FAILED.step_refused': 'The site {domain} was not created, and nothing was run with the site’s account: this server is missing something CelikPanel needs to run PHP’s own steps inside the site’s protection. Nothing was left behind and no other site was touched; websites that run keep running. Who acts: the server’s administrator. Next: correct what the details name on the server, then create the site again.',
    'runtime.reason.step_refused': 'The server refused to run this step with the site’s account, so nothing was run: it is missing something CelikPanel needs to run it inside the site’s protection. A program that ran keeps running. Who acts: the server’s administrator (the server’s line below names what). Next: correct it on the server, then start this again.',
    'svcapps.reason.step_refused': 'The server refused to run this step with the site’s account, so nothing was run: it is missing something CelikPanel needs to run it inside the site’s protection. An application that ran keeps running. Who acts: the server’s administrator (the server’s line names what). Next: correct it on the server, then start this again.',
    // Moved here from the part "siteView" (its budget is full): a folder below which sites' folders
    // are bound could not be made a mount point of its own, binds stay hidden below it, or a mount of
    // the owner's own is there ({domain}: the folders). Until it holds, every step with a site's
    // account is refused, so the line says what stops.
    'pnow.site_view.body_mount_table': 'These folders could not be made mount points of their own, binds stayed hidden below them, or a mount of the server owner’s own is there, which CelikPanel leaves as it is: {domain}. Sites run as before, but the domains of the sites bound below them can show in the mount table of other sites’ programs, and until this holds CelikPanel runs nothing with a site’s account on this server: database imports, restores and moves, application installs, new PHP sites, PHP settings and the PHP version switch stop with this reason. Who acts: the administrator. Next: on the server, sudo journalctl -u celikpanel-agent and sudo findmnt -o TARGET,SOURCE,PROPAGATION <folder> say why; a mount of your own there goes elsewhere. CelikPanel tries again at each check and at each start of a site’s program; this line goes by itself once it holds, for hidden binds at the latest when the server restarts.',
    'import.detail.stepRefused': 'Not imported: the server refused to load this database with the site’s account, so nothing was loaded into it. Who acts: the server’s administrator. Next: correct on the server what it says, then import it again. The server says: {line}',
} as const;

export type SiteStepScreenKey = keyof typeof enSiteStepScreens;
