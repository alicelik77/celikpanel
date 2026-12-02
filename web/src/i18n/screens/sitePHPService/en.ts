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
    'pnow.site_php_stopped.body': '{domain} runs its PHP in a service of its own, {other}, and that service has stopped, so the site’s PHP pages answer with an error. The administrator opens the site’s PHP settings and presses Apply beside its PHP version: CelikPanel starts the service again and checks that it answers, and this line goes away. If it stops again, systemctl status {other} and journalctl -u {other} on the server say why.',
    'pnow.site_php_stopped.action': 'Open its PHP settings',
    'emg.effect.sitePHPDisabled': 'The sites’ own PHP services named here were stopped and do not start when the server restarts. They are not locked like the shared PHP service: the server’s owner can still start one by hand. Re-enabling this version starts again those that ran before.',
} as const;

export type SitePHPServiceScreenKey = keyof typeof enSitePHPServiceScreens;
