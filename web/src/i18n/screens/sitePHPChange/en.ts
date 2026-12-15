// SCREEN catalogue part "sitePHPChange" (R3a fix round, 3 Dec 2026): what a change of a
// site whose PHP runs in a service of its own says after the two independent reviews -
// the site's account not proved to be the site's (err.SITE_PHP_OWN_SERVICE.identity),
// Apply refused while the security emergency keeps that service stopped
// (err.SECURITY_EMERGENCY_MAINTENANCE.own_php), Apply that kept a file changed on the
// server (php.reappliedKept, php.reappliedUnconfirmed) or restarted a running service the
// web server could not reach (php.reappliedRestarted, third fix round), a version chosen for a service
// that was not running (php.changedStopped) and a deletion refused while an application
// step runs on the site (err.DOMAIN_DELETE_STEP_RUNNING). A part of its own, so no
// existing part's budget changes.
//
// EKRAN katalogu parçası "sitePHPChange": kendi PHP hizmeti olan sitenin
// değişikliklerinin, iki bağımsız incelemeden sonra söyledikleri.

export const enSitePHPChangeScreens = {
    'err.SITE_PHP_OWN_SERVICE.identity': 'CelikPanel could not confirm on the server that the system account of this site’s PHP belongs to this site, so nothing was changed and the site keeps running as it did. The server administrator checks that account on the server (the details name it and where it should live); then make the change again.',
    'err.SECURITY_EMERGENCY_MAINTENANCE.own_php': 'This site’s PHP was stopped and kept from starting because its PHP version has a security problem, so CelikPanel did not start it again and nothing was changed. Choose another PHP version for the site here, then press Apply: its PHP starts again on that version.',
    'php.reappliedKept': 'PHP {version} applied again; the site’s PHP answers. A file of its own PHP service was changed on the server: CelikPanel kept that file and runs the service with it. The site’s Configuration file section shows it.',
    'php.reappliedUnconfirmed': 'PHP {version} applied again and the site’s PHP answers, but its own PHP service runs from a file changed on the server, and CelikPanel could not confirm that the site’s limits and protection hold in it.{why} The service was not stopped. To give it CelikPanel’s own file, open the site’s Configuration file section and take CelikPanel’s text.',
    // R3a third fix round: Apply found the running service unreachable for the web server and restarted it.
    'php.reappliedRestarted': 'PHP {version} applied again. Its own PHP service was running, but the web server could not reach it, so CelikPanel restarted that service once; the site’s PHP answers now.',
    'php.changedStopped':'PHP {version} chosen for the site. Its own PHP service was not running before and was not started, so the site’s PHP pages still answer with an error. Press Apply beside the version to start it.',
    'err.DOMAIN_DELETE_STEP_RUNNING': 'Nothing was deleted: an application is being set up or removed on {domain} right now. Wait until that ends (the domain’s Applications section shows it), then delete the domain again.',
    // The administrator's line: the site's own PHP service runs from a file kept as changed on the server.
    'pnow.site_php_owner_file.title': 'The PHP of {domain} runs from a file changed on the server',
    'pnow.site_php_owner_file.body': '{domain}’s own PHP service {other} runs from a file that was changed on the server. CelikPanel kept that file, so the site’s limits and protection in it are as the file says. If the change is meant to stay, nothing needs to be done. If not, the administrator opens the site’s configuration files and takes CelikPanel’s text, then presses Apply beside the site’s PHP version; this line goes away at the next reading.',
    'pnow.site_php_owner_file.action': 'Open its configuration files',
    // R3a second fix round: a lab server's configuration from an earlier test build (moved here
    // from the part sitePHPService in the third fix round, for that part's size budget).
    'pnow.site_php_socket_earlier.title': 'The PHP service of {domain} must be applied again',
    'pnow.site_php_socket_earlier.body': '{domain}’s own PHP service {other} uses a socket place an earlier test build of CelikPanel gave it. It serves now, but it would not start again after a stop. The administrator opens the site’s PHP settings and presses Apply beside its PHP version: CelikPanel writes its files anew and restarts it once, and this line goes away at the next reading.',
    'pnow.site_php_socket_earlier.action': 'Open its PHP settings',
} as const;

export type SitePHPChangeScreenKey = keyof typeof enSitePHPChangeScreens;
