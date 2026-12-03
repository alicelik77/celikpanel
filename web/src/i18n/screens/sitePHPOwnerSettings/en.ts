// SCREEN catalogue part "sitePHPOwnerSettings" (R3a third fix round, 3 Dec 2026): what a
// site whose PHP runs in a service of its own says when the server's owner added settings
// beside that service on the server (its systemd drop-in folder): Apply answers that the
// service runs with them and was not stopped (php.reappliedDropIn), and the Problems now
// line names them while the site's limits are not confirmed with them (fourth fix round:
// the drop-in files) (pnow.site_php_owner_file.body_drop_in; its title and action are
// the owner-file line's). M6: Apply answers that the service's step that connects the web
// server to it refused, because something else was in its place
// (err.SITE_PHP_OWN_SERVICE.socket_refused). A part of its own, so no existing part's
// budget changes. Fifth fix round (SF-b): the words say that the limits could not be
// confirmed and what failed ({why}: php.limitsWhy with the Agent's reason, or nothing
// where it was not said or the reader is not an administrator), and that the settings
// are present and may be the cause. Sixth fix round (minor 2): a chosen version whose
// shared PHP service is turned off on the server while no security emergency holds it
// (err.SITE_PHP_OWN_SERVICE.version_off).
//
// EKRAN katalogu parçası "sitePHPOwnerSettings": sitenin kendi PHP hizmetinin yanına
// sunucuda eklenmiş ayarlar (systemd ek dosyaları klasörü) olduğunda ve hizmetin web
// sunucusuna bağlanma adımı reddettiğinde söylenenler.

export const enSitePHPOwnerSettingsScreens = {
    'php.reappliedDropIn': 'PHP {version} applied again and the site’s PHP answers, but the site’s limits and protection could not be confirmed.{why} Settings added to its own PHP service on the server are present and may be the cause; CelikPanel never changes them. The service was not stopped. The server administrator checks what failed; if those settings are the cause and are not meant to stay, the administrator removes them on the server and restarts the service.',
    'pnow.site_php_owner_file.body_drop_in': '{domain}’s own PHP service runs, but the site’s limits and protection could not be confirmed.{why} Settings added on the server are present in {other} (systemd drop-ins) and may be the cause; CelikPanel never reads, writes or removes them. The server owner checks what failed; if those settings are the cause and are not meant to stay, the server owner moves them away, runs sudo systemctl daemon-reload and restarts the service. The line goes once the limits are confirmed.',
    'php.limitsWhy': 'What failed: {reason}.',
    'err.SITE_PHP_OWN_SERVICE.socket_refused': 'This site’s PHP was not started: in the place where the site’s PHP takes requests the server found something CelikPanel did not put there, and refused to connect the web server to it. Pressing Apply again does not help until the server administrator has dealt with it on the server (the details say what was found); then apply the site’s PHP version again.',
    // R3a sixth fix round (minor 2): the chosen version is turned off on the server, not by a security emergency.
    'err.SITE_PHP_OWN_SERVICE.version_off': 'The chosen PHP version is turned off on this server, so nothing was changed and the site keeps its PHP version. Choose another version, or ask the server administrator to turn it on again (the details say what the server reports).',
} as const;

export type SitePHPOwnerSettingsScreenKey = keyof typeof enSitePHPOwnerSettingsScreens;
