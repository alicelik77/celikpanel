// SCREEN catalogue part "sitePHPService" (R3a parts 5 and 6, 2 Dec 2026): what the
// screens say of a site whose PHP runs in a PHP service of its own once this release
// writes them - the site's PHP page (php.own*), the Problems now line of such a service
// that does not run (pnow.site_php_stopped.*) and the security emergency's note on such
// services, which its lock stops and keeps from starting at boot
// (emg.effect.sitePHPDisabled). A new part beside sitePHPOwn, which has no room; no
// existing part's budget is raised.
//
// EKRAN katalogu parçası "sitePHPService": PHP'si kendine ait bir hizmette çalışan
// sitenin PHP sayfası, çalışmayan hizmetin sorun satırı ve acil durum notu.

export const enSitePHPServiceScreens = {
    // The site's PHP page: everyone who sees the page (no unit, path or command).
    'php.own': 'This site’s PHP runs in a PHP service of its own, inside the site’s limits. A change here reaches this site alone.',
    // The administrator also reads the service's name and the commands that show it.
    'php.ownAdmin': 'On the server it is the service {unit}: {status} shows it and {journal} its log.',
    // The service does not run: the problem and its fix together.
    'php.ownStopped': 'This site’s own PHP service is not running, so its PHP pages answer with an error. Press Apply beside its PHP version: CelikPanel starts that service again and checks that it answers.',
    'php.reloadWarningOwn': 'Changing the version restarts this site’s own PHP service once; its pages may answer with an error for a moment. No other site is touched.',
    'pnow.site_php_stopped.title': 'The PHP of {domain} is not running',
    'pnow.site_php_stopped.body': '{domain} runs its PHP in a service of its own, {other}, and that service has stopped, so the site’s PHP pages answer with an error. The administrator opens the site’s PHP settings and presses Apply beside its PHP version: CelikPanel starts the service again and checks that it answers, and this line goes away. If it stops again, sudo systemctl status {other} and sudo journalctl -u {other} on the server say why.',
    'pnow.site_php_stopped.action': 'Open its PHP settings',
    // R3a fix round: it runs, but its socket folder is not as the service made it.
    'pnow.site_php_socket_unsafe.title': 'The PHP socket of {domain} is not as its service made it',
    // R3a second fix round: the web server uses only a socket root published after its check.
    'pnow.site_php_socket_unsafe.body': '{domain}’s own PHP service {other} runs, but the socket the web server uses for it is missing or is not that service’s own. CelikPanel does not connect to it and changed nothing; the site’s PHP pages answer with an error, and no other site’s PHP is reached. The administrator opens the site’s PHP settings and presses Apply beside its PHP version, or restarts the service on the server with sudo systemctl restart {other}: both are safe, the socket is checked again before it is published, and this line goes away at the next reading. If it comes back, the site’s own files put something in its folder: look at them before the next start.',
    'pnow.site_php_socket_unsafe.action': 'Open its PHP settings',
    // R3a second fix round: a lab server's configuration from an earlier test build.
    'pnow.site_php_socket_earlier.title': 'The PHP service of {domain} must be applied again',
    'pnow.site_php_socket_earlier.body': '{domain}’s own PHP service {other} uses a socket place an earlier test build of CelikPanel gave it. It serves now, but it would not start again after a stop. The administrator opens the site’s PHP settings and presses Apply beside its PHP version: CelikPanel writes its files anew and restarts it once, and this line goes away at the next reading.',
    'pnow.site_php_socket_earlier.action': 'Open its PHP settings',
    // R3a fix round: a new site's PHP service refused by the server itself (not "Try again").
    'err.SITE_PHP_SERVICE_FAILED.refused': 'The site {domain} was not created: this server refused to set up its own PHP service, for a reason on the server itself. Nothing was left behind and no other site was touched. Trying again will not help until the server administrator fixes that reason (the details and the panel’s log name it); then create the site again.',
    // The site's "down" line when the cause is that service (R3a part 6).
    'pnow.site_down.body_own_php': 'The site answers with an error because its own PHP service is not running (the line about its PHP here). The administrator opens the site’s PHP settings and presses Apply beside its PHP version: CelikPanel starts the service again, and this line goes away at the next good check.',
    // The Restarts card: a site's own PHP service serves that one site.
    'life.restarts.interruption.php_site': 'Restarting it interrupts this one site’s PHP for about a second; no other site is touched.',
    'emg.effect.sitePHPDisabled': 'The sites’ own PHP services named here were stopped and do not start when the server restarts. They are not locked like the shared PHP service: the server’s owner can still start one by hand. Re-enabling this version starts again those that ran before.',
} as const;

export type SitePHPServiceScreenKey = keyof typeof enSitePHPServiceScreens;
