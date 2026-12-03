// SCREEN catalogue part "sitePHPOwnerSettings" (R3a third fix round, 3 Dec 2026): what a
// site whose PHP runs in a service of its own says when the server's owner added settings
// beside that service on the server (its systemd drop-in folder): Apply answers that the
// service runs with them and was not stopped (php.reappliedDropIn), and the Problems now
// line names that folder (pnow.site_php_owner_file.body_drop_in; its title and action are
// the owner-file line's). A part of its own, so no existing part's budget changes.
//
// EKRAN katalogu parçası "sitePHPOwnerSettings": sitenin kendi PHP hizmetinin yanına
// sunucuda eklenmiş ayarlar (systemd ek dosyaları klasörü) olduğunda söylenenler.

export const enSitePHPOwnerSettingsScreens = {
    'php.reappliedDropIn': 'PHP {version} applied again and the site’s PHP answers, but its own PHP service also runs with settings added to it on the server. CelikPanel keeps them and never changes them, so it could not confirm that the site’s limits and protection hold with them. The service was not stopped. The server administrator looks at those settings on the server; if they are not meant to stay, the administrator removes them there and restarts the service.',
    'pnow.site_php_owner_file.body_drop_in': '{domain}’s own PHP service runs with settings added on the server in {other} (systemd drop-ins). CelikPanel never reads, writes or removes them, so it does not confirm the site’s limits and protection with them. If they are meant to stay, nothing needs to be done. If not, the server owner moves that folder away on the server, then runs systemctl daemon-reload and restarts the service; this line goes away at the next reading.',
} as const;

export type SitePHPOwnerSettingsScreenKey = keyof typeof enSitePHPOwnerSettingsScreens;
