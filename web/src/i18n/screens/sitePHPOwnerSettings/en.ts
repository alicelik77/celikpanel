// SCREEN catalogue part "sitePHPOwnerSettings" (R3a third fix round, 3 Dec 2026): what a
// site whose PHP runs in a service of its own says when the server's owner added settings
// beside that service on the server (its systemd drop-in folder): Apply answers that the
// service runs with them and was not stopped (php.reappliedDropIn), and the Problems now
// line names them while the site's limits are not confirmed with them (fourth fix round:
// the drop-in files) (pnow.site_php_owner_file.body_drop_in; its title and action are
// the owner-file line's). M6: Apply answers that the service's step that connects the web
// server to it refused, because something else was in its place
// (err.SITE_PHP_OWN_SERVICE.socket_refused). A part of its own, so no existing part's
// budget changes.
//
// EKRAN katalogu parçası "sitePHPOwnerSettings": sitenin kendi PHP hizmetinin yanına
// sunucuda eklenmiş ayarlar (systemd ek dosyaları klasörü) olduğunda ve hizmetin web
// sunucusuna bağlanma adımı reddettiğinde söylenenler.

export const enSitePHPOwnerSettingsScreens = {
    'php.reappliedDropIn': 'PHP {version} applied again and the site’s PHP answers, but its own PHP service also runs with settings added to it on the server. CelikPanel keeps them and never changes them, so it could not confirm that the site’s limits and protection hold with them. The service was not stopped. The server administrator looks at those settings on the server; if they are not meant to stay, the administrator removes them there and restarts the service.',
    'pnow.site_php_owner_file.body_drop_in': '{domain}’s own PHP service runs with settings added on the server in {other} (systemd drop-ins). CelikPanel never reads, writes or removes them, and the site’s limits and protection could not be confirmed with them in place. If they are meant to stay, nothing needs to be done. If not, the server owner moves them away on the server, then runs sudo systemctl daemon-reload and restarts the service; this line goes away at the next reading.',
    'err.SITE_PHP_OWN_SERVICE.socket_refused': 'This site’s PHP was not started: in the place where the site’s PHP takes requests the server found something CelikPanel did not put there, and refused to connect the web server to it. Pressing Apply again does not help until the server administrator has dealt with it on the server (the details say what was found); then apply the site’s PHP version again.',
} as const;

export type SitePHPOwnerSettingsScreenKey = keyof typeof enSitePHPOwnerSettingsScreens;
