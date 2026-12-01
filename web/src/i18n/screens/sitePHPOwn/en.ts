// SCREEN catalogue part "sitePHPOwn" (R3-0 fix round, 2 Dec 2026): what the
// screens say of a site whose PHP runs in a PHP service of its own, which a
// newer CelikPanel release set up - the refusals of its changes and its
// deletion and the way out once that service is gone (err.SITE_PHP_OWN_SERVICE*,
// moved here from "errors", whose Turkish file has no room). A new part, so
// no existing part's budget is raised.
//
// EKRAN katalogu parçası "sitePHPOwn": PHP'si kendine ait bir hizmette
// çalışan sitenin retleri ve o hizmet kaldırıldığında izlenecek yol.

export const enSitePHPOwnScreens = {
    'err.SITE_PHP_OWN_SERVICE': 'This site’s PHP runs in a PHP service of its own, which a newer CelikPanel release set up. This release reads that service but does not change it, so nothing was changed and the site keeps serving. The server administrator can make this change possible: by installing the newer CelikPanel release again, or by removing that service on the server.',
    'err.SITE_PHP_OWN_SERVICE.change': 'This site’s PHP runs in a PHP service of its own, {unit}, which a newer CelikPanel release set up. This release reads that service but does not change it, so nothing was changed and the site keeps serving. The newer CelikPanel release makes this change: install it again from the panel’s update page, then make the change again. If that release cannot be installed, stop and remove the service on the server with {command} (this removes {unit_file} and {config_file}). The site’s PHP is then off until its PHP version is chosen again on its PHP settings page, which gives the site this release’s PHP pool.',
    'err.SITE_PHP_OWN_SERVICE.delete': 'This site’s PHP runs in a PHP service of its own, {unit}, which a newer CelikPanel release set up and this release cannot remove, so the site was not deleted and nothing was changed. The newer CelikPanel release deletes such a site: install it again from the panel’s update page, then delete the site. If that release cannot be installed, stop and remove the service on the server with {command} (this removes {unit_file} and {config_file}); then delete the site again here.',
    'err.SITE_PHP_OWN_SERVICE.gone': 'This site’s own PHP service, which a newer CelikPanel release had set up, is no longer on the server, so the site’s PHP does not run now. Nothing was changed. Choose the site’s PHP version again on its PHP settings page: CelikPanel then gives the site this release’s PHP pool and the site serves PHP again.',
} as const;

export type SitePHPOwnScreenKey = keyof typeof enSitePHPOwnScreens;
