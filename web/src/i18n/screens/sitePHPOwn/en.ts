// SCREEN catalogue part "sitePHPOwn" (R3-0 fix round, 2 Dec 2026): what the
// screens say of a site whose PHP runs in a PHP service of its own, which a
// newer CelikPanel release set up - the refusals of its changes and its
// deletion and the way out once that service is gone (err.SITE_PHP_OWN_SERVICE*,
// moved here from "errors", whose Turkish file has no room), and a newer
// release's unfinished move of its PHP on the site's card and in Problems now
// (slim.kept.laterRelease, pnow.site_move_kept.body_later_release; the parts
// of those prefixes have no room), and the security emergency's note that it
// stops such services without locking them (emg.effect.sitePHPNotLocked). A
// new part, so no existing part's budget is raised.
//
// EKRAN katalogu parçası "sitePHPOwn": PHP'si kendine ait bir hizmette
// çalışan sitenin retleri ve o hizmet kaldırıldığında izlenecek yol.

export const enSitePHPOwnScreens = {
    'err.SITE_PHP_OWN_SERVICE': 'This site’s PHP runs in a PHP service of its own, which a newer CelikPanel release set up. This release reads that service but does not change it, so nothing was changed and the site keeps serving. The server administrator can make this change possible: by installing the newer CelikPanel release again, or by removing that service on the server.',
    'err.SITE_PHP_OWN_SERVICE.change': 'This site’s PHP runs in a PHP service of its own, {unit}, which a newer CelikPanel release set up. This release reads that service but does not change it, so nothing was changed and the site keeps serving. The newer CelikPanel release makes this change: install it again from the panel’s update page, then make the change again. If that release cannot be installed, stop and remove the service on the server with {command} (this removes {unit_file} and {config_file}). The site’s PHP is then off until its PHP version is chosen again on its PHP settings page, which gives the site this release’s PHP pool.',
    // R3a: a new PHP site whose own PHP service could not be set up was not created.
    'err.SITE_PHP_SERVICE_FAILED.program_missing': 'The site {domain} was not created: PHP {version} on this server is missing its PHP-FPM program, which the site’s own PHP service runs. Nothing was left behind. The server administrator installs PHP {version} again on the Components page, or another PHP version is chosen; then create the site again.',
    'err.SITE_PHP_SERVICE_FAILED.file_kept': 'The site {domain} was not created: a file of its PHP service is already on the server and was not written by CelikPanel, so CelikPanel kept it. Nothing else was left behind. The server administrator moves that file away on the server (the details name it); then create the site again.',
    'err.SITE_PHP_SERVICE_FAILED.failed': 'The site {domain} was not created: its own PHP service did not start or did not answer. Nothing was left behind and no other site was touched. Try again. If it fails again, the server administrator reads the reason in the details, fixes it, then creates the site again.',
    'err.SITE_PHP_SERVICE_FAILED.unconfirmed': 'The site {domain} was not created: its own PHP service could not be set up, and CelikPanel could not confirm that everything made for the site was removed, so the domain stays in the list. Delete the domain there, then create the site again. The server administrator reads the reason in the details.',
    'err.SITE_PHP_OWN_SERVICE.gone': 'This site’s own PHP service, which a newer CelikPanel release had set up, is no longer on the server, so the site’s PHP does not run now. Nothing was changed. Choose the site’s PHP version again on its PHP settings page: CelikPanel then gives the site this release’s PHP pool and the site serves PHP again.',
    // A newer release's unfinished move of a site's PHP (the site's card and Problems now).
    'slim.kept.laterRelease': 'A newer CelikPanel release was moving this site’s PHP into a service of its own when this server went back to this release. This release neither finishes nor undoes that move and keeps its record as it is, so there is nothing to try again here. Installing the newer CelikPanel release again finishes it. Until then no other site is moved into its limits.',
    // The security emergency's lock of a PHP version, beside its result line.
    'emg.effect.sitePHPNotLocked': 'The sites’ own PHP services named here were stopped but not locked: they start again if the server restarts while the emergency lasts.',
    'pnow.site_move_kept.body_later_release': 'A newer CelikPanel release was moving this site’s PHP into a service of its own when the server went back to this release. This release neither finishes nor undoes that move; installing the newer CelikPanel release again finishes it. Until then no other site is moved into its limits.',
} as const;

export type SitePHPOwnScreenKey = keyof typeof enSitePHPOwnScreens;
