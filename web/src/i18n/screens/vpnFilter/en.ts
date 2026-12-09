// SCREEN catalogue part "vpnFilter" (8 December 2026): the VPN's forward
// filter - what a VPN device reaches, said on the VPN page (vpn.reach), and
// the Problems now lines of a server that already ran the VPN where the
// filter could not be brought by itself: a configuration or table the owner
// changed (pnow.vpn_forward_owner_changed) and a step that did not finish
// (pnow.vpn_forward_failed). {domain} is the exact line that holds the
// filter, {other} what was found changed or why the step did not finish.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// "vpnFilter" ekran parçası: VPN cihazının neye ulaştığı ve süzgecin kendi
// kendine getirilemediği sunucunun Şu anki sorunlar satırları.

export const enVpnFilterScreens = {
    'vpn.reach': 'The VPN carries your devices’ traffic to the internet through this server. Addresses on the server’s private network, the provider’s internal services and other accounts’ VPN devices cannot be reached through it.',
    'pnow.vpn_forward_owner_changed.title': 'The VPN does not limit its devices yet',
    'pnow.vpn_forward_owner_changed.body': '{other} was changed on the server, so CelikPanel did not change it. Until the limit is in place, devices connected to this server’s VPN can reach its private network, the provider’s internal services (169.254.169.254 among them) and each other. The server owner adds this line under [Interface] in /etc/wireguard/wg0.conf, after the PostUp line that ends in masquerade, if it is not there yet: {domain} Then the owner restarts the VPN with sudo systemctl restart wg-quick@wg0; devices reconnect by themselves. This line goes away by itself once the limit is seen.',
    'pnow.vpn_forward_owner_changed.action': 'Open VPN',
    'pnow.vpn_forward_failed.title': 'Limiting the VPN’s devices did not finish',
    'pnow.vpn_forward_failed.body': 'CelikPanel could not finish adding the limit to this server’s VPN: {other}. The VPN keeps running and no device was disconnected. Until the limit is in place, its devices may reach this server’s private network, the provider’s internal services and each other. CelikPanel tries again at its next start. To add the limit now, the administrator puts this line under [Interface] in /etc/wireguard/wg0.conf, after the PostUp line that ends in masquerade: {domain} Then sudo systemctl restart wg-quick@wg0; devices reconnect by themselves. This line goes away by itself once the limit is seen.',
    'pnow.vpn_forward_failed.action': 'Open VPN',
    // Recent activity: the step added the limit by itself (audit action
    // vpn.forward_filter.applied).
    'dashboard.audit.action.vpn.forward_filter.applied': 'added the limit to the VPN: its devices reach only the internet',
} as const;

export type VpnFilterScreenKey = keyof typeof enVpnFilterScreens;
