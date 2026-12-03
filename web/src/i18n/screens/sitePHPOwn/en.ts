// SCREEN catalogue part "sitePHPOwn" (R3-0 fix round, 2 Dec 2026; R3a): what the
// screens say of a site whose PHP runs in a PHP service of its own - a change
// refused because its PHP moved meanwhile, the way on once that service is
// gone, its version applied again (php.reapply*) (err.SITE_PHP_OWN_SERVICE*,
// moved here from "errors", whose Turkish file has no room), and a newer
// release's unfinished move of its PHP on the site's card and in Problems now
// (slim.kept.laterRelease, pnow.site_move_kept.body_later_release; the parts
// of those prefixes have no room), and the security emergency's note that it
// stops such services without locking them (emg.effect.sitePHPNotLocked; since
// R3a part 5 only beside a line alpha.155 wrote: this release's lock disables
// them, emg.effect.sitePHPDisabled in "sitePHPService"). A new part, so no
// existing part's budget is raised.
//
// EKRAN katalogu parçası "sitePHPOwn": PHP'si kendine ait bir hizmette
// çalışan sitenin retleri ve o hizmet kaldırıldığında izlenecek yol.

export const enSitePHPOwnScreens = {
    // R3a part 4: every change of such a site goes to its own service; this
    // refusal is left for a site whose PHP moved while the change was made.
    'err.SITE_PHP_OWN_SERVICE': 'This site’s PHP moved between the server’s shared PHP service and a PHP service of its own while this change was being made, so nothing was changed and the site keeps serving. Open the page again and make the change again.',
    'err.SITE_PHP_OWN_SERVICE.change': 'This site’s PHP moved between the server’s shared PHP service and its own PHP service, {unit}, while this change was being made, so nothing was changed and the site keeps serving. Open the page again and make the change again. On the server, {status} shows that service and {journal} its log.',
    'php.reapplyConfirm': 'Apply PHP {version} again for this site? CelikPanel checks the site’s own PHP service, sets up again what is missing of it and makes sure it answers. No other site is touched.',
    'php.reapplied': 'PHP {version} applied again; the site’s PHP answers.',
    // R3a: a new PHP site whose own PHP service could not be set up was not created.
    'err.SITE_PHP_SERVICE_FAILED.program_missing': 'The site {domain} was not created: PHP {version} on this server is missing its PHP-FPM program, which the site’s own PHP service runs. Nothing was left behind. The server administrator installs PHP {version} again on the Components page, or another PHP version is chosen; then create the site again.',
    'err.SITE_PHP_SERVICE_FAILED.file_kept': 'The site {domain} was not created: a file of its PHP service is already on the server and was not written by CelikPanel, so CelikPanel kept it. Nothing else was left behind. The server administrator moves that file away on the server (the details name it); then create the site again.',
    'err.SITE_PHP_SERVICE_FAILED.failed': 'The site {domain} was not created: its own PHP service did not start or did not answer. Nothing was left behind and no other site was touched. Try again. If it fails again, the server administrator reads the reason in the details, fixes it, then creates the site again.',
    'err.SITE_PHP_SERVICE_FAILED.unconfirmed': 'The site {domain} was not created: its own PHP service could not be set up, and CelikPanel could not confirm that everything made for the site was removed, so the domain stays in the list. Delete the domain there, then create the site again. The server administrator reads the reason in the details.',
    'err.SITE_PHP_OWN_SERVICE.gone': 'This site’s own PHP service is no longer (all) on the server, so the site’s PHP may not run now. Nothing was changed. Apply the site’s PHP version again on its PHP settings page: CelikPanel sets that service up again and the site serves PHP again.',
    // A newer release's unfinished move of a site's PHP (the site's card and Problems now).
    'slim.kept.laterRelease': 'A newer CelikPanel release was moving this site’s PHP into a service of its own when this server went back to this release. This release neither finishes nor undoes that move and keeps its record as it is, so there is nothing to try again here. Installing the newer CelikPanel release again finishes it. Until then no other site is moved into its limits.',
    // The security emergency's lock of a PHP version, beside its result line.
    'emg.effect.sitePHPNotLocked': 'The sites’ own PHP services named here were stopped but not locked: they start again if the server restarts while the emergency lasts.',
    'pnow.site_move_kept.body_later_release': 'A newer CelikPanel release was moving this site’s PHP into a service of its own when the server went back to this release. This release neither finishes nor undoes that move; installing the newer CelikPanel release again finishes it. Until then no other site is moved into its limits.',
} as const;

export type SitePHPOwnScreenKey = keyof typeof enSitePHPOwnScreens;
