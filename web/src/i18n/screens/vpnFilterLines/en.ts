// SCREEN catalogue part "vpnFilterLines" (first fix round of the VPN's
// filter, 10 December 2026): the administrator's Problems now lines about
// the VPN's limit (cmd/panel/vpn_forward_filter.go). {domain} is the exact
// line to add (a body without it, _noline, when it could not be known),
// {other} what was found changed (pnow.vpn_forward.part.*) or why the step
// did not finish (pnow.vpn_forward.reason.*), {detail} the technical detail
// for the administrator, marked as such. A part of its own, so no part's
// budget is raised.
//
// "vpnFilterLines" ekran parçası: VPN sınırı için yöneticinin Şu anki
// sorunlar satırları.

export const enVpnFilterLinesScreens = {
    'pnow.vpn_forward.part.config': 'The VPN’s configuration file /etc/wireguard/wg0.conf',
    'pnow.vpn_forward.part.table': 'The VPN’s table of rules on the server',
    'pnow.vpn_forward.part.unknown': 'The VPN’s configuration or its table of rules',
    'pnow.vpn_forward.reason.read': 'the VPN’s configuration file could not be read',
    'pnow.vpn_forward.reason.interface': 'the VPN’s network interface could not be checked',
    'pnow.vpn_forward.reason.table': 'the VPN’s rules on the server could not be read',
    'pnow.vpn_forward.reason.apply': 'the server did not take the new rules',
    'pnow.vpn_forward.reason.verify': 'the new rules were not found when they were read back',
    'pnow.vpn_forward.reason.write': 'the VPN’s configuration file could not be written',
    'pnow.vpn_forward.reason.unknown': 'the reason was not recorded',
    'pnow.vpn_forward.detail': ' Technical detail, for the administrator: {detail}',
    'pnow.vpn_forward_owner_changed.title': 'The VPN does not limit its devices yet',
    'pnow.vpn_forward_owner_changed.body': '{other} was changed on the server, so CelikPanel did not change it. Until the limit is in place, devices connected to this server’s VPN can reach its private network, the provider’s internal services (169.254.169.254 among them) and other accounts’ devices, and programs on this server can open connections to the devices. The server owner adds this line under [Interface] in /etc/wireguard/wg0.conf, right after the PostUp line that holds masquerade, if it is not there yet: {domain} Then the owner restarts the VPN with sudo systemctl restart wg-quick@wg0: connected devices lose the tunnel for a few seconds and reconnect by themselves. This line goes away by itself once the limit is both running and in the file.{detail}',
    'pnow.vpn_forward_owner_changed.body_noline': '{other} was changed on the server, so CelikPanel did not change it. Until the limit is in place, devices connected to this server’s VPN can reach its private network, the provider’s internal services (169.254.169.254 among them) and other accounts’ devices, and programs on this server can open connections to the devices. CelikPanel could not tell which network interface the VPN’s traffic leaves through, so it cannot give the line to add yet; it looks again at its next start.{detail}',
    'pnow.vpn_forward_owner_changed.body_permissions': 'The VPN’s configuration file /etc/wireguard/wg0.conf, or its folder, no longer has the owner and permissions CelikPanel set (owner root; 0600 for the file, 0700 for the folder), so CelikPanel did not read it. Until the limit is in place, devices connected to this server’s VPN can reach its private network, the provider’s internal services and other accounts’ devices, and programs on this server can open connections to the devices. If the server owner did not mean to change them, they are put back with sudo chown root:root /etc/wireguard /etc/wireguard/wg0.conf, sudo chmod 700 /etc/wireguard and sudo chmod 600 /etc/wireguard/wg0.conf; CelikPanel looks again at its next start.{detail}',
    'pnow.vpn_forward_owner_changed.action': 'Open VPN',
    'pnow.vpn_forward_removed.title': 'The line that limits the VPN’s devices was removed',
    'pnow.vpn_forward_removed.body': 'CelikPanel had added the limit’s line to /etc/wireguard/wg0.conf, and it is no longer there. CelikPanel does not put it back: the server owner decides this file. Once the VPN restarts without it, devices connected to this server’s VPN can again reach its private network, the provider’s internal services (169.254.169.254 among them) and other accounts’ devices, and programs on this server can again open connections to the devices. To have the limit again, the server owner adds this line under [Interface], right after the PostUp line that holds masquerade: {domain} Then sudo systemctl restart wg-quick@wg0: connected devices lose the tunnel for a few seconds and reconnect by themselves. This line goes away by itself once the limit is both running and in the file.',
    'pnow.vpn_forward_removed.action': 'Open VPN',
    'pnow.vpn_forward_failed.title': 'Limiting the VPN’s devices did not finish',
    'pnow.vpn_forward_failed.body': 'CelikPanel could not finish adding the limit to this server’s VPN: {other}. The VPN keeps running and no device was disconnected. Until the limit is in place, its devices may reach this server’s private network, the provider’s internal services and other accounts’ devices, and programs on this server may open connections to the devices. CelikPanel tries again at its next start. To add the limit now, the administrator puts this line under [Interface] in /etc/wireguard/wg0.conf, right after the PostUp line that holds masquerade: {domain} Then sudo systemctl restart wg-quick@wg0: connected devices lose the tunnel for a few seconds and reconnect by themselves. This line goes away by itself once the limit is both running and in the file.{detail}',
    'pnow.vpn_forward_failed.body_noline': 'CelikPanel could not finish adding the limit to this server’s VPN: {other}. The VPN keeps running and no device was disconnected. Until the limit is in place, its devices may reach this server’s private network, the provider’s internal services and other accounts’ devices, and programs on this server may open connections to the devices. CelikPanel tries again at its next start, and gives the line to add once it can read the VPN’s configuration.{detail}',
    'pnow.vpn_forward_failed.body_restarting': 'The VPN was restarting while CelikPanel added the limit, so the result is not known yet. CelikPanel tries again in a few minutes and at its next start; nothing needs to be done now. Until the limit is in place, devices connected to this server’s VPN may reach its private network, the provider’s internal services and other accounts’ devices.',
    'pnow.vpn_forward_failed.action': 'Open VPN',
    'pnow.vpn_forward_unloaded.title': 'The VPN’s rules are not loaded',
    'pnow.vpn_forward_unloaded.body': 'The limit’s line is in /etc/wireguard/wg0.conf, but the VPN’s rules are no longer loaded on the server (a firewall service that was restarted can clear them). Until they are loaded again, devices connected to this server’s VPN are not limited, and they may not reach the internet either. Restarting the VPN loads them again: sudo systemctl restart wg-quick@wg0; connected devices lose the tunnel for a few seconds and reconnect by themselves. This line goes away by itself once the limit is both running and in the file.',
    'pnow.vpn_forward_unloaded.action': 'Open VPN',
    'pnow.vpn_forward_unknown.title': 'Whether the VPN limits its devices could not be checked yet',
    'pnow.vpn_forward_unknown.body': 'The server stayed busy, or CelikPanel’s agent did not answer, so CelikPanel could not check the VPN’s limit after its start. A read shows the limit is not both running and in the configuration file, so devices connected to this server’s VPN may reach its private network, the provider’s internal services and other accounts’ devices. The next panel start tries again. To add the limit now, the administrator puts this line under [Interface] in /etc/wireguard/wg0.conf, right after the PostUp line that holds masquerade, if it is not there yet: {domain} Then sudo systemctl restart wg-quick@wg0: connected devices lose the tunnel for a few seconds and reconnect by themselves. This line goes away by itself once the limit is both running and in the file.',
    'pnow.vpn_forward_unknown.body_noline': 'The server stayed busy, or CelikPanel’s agent did not answer, so CelikPanel could not check the VPN’s limit after its start. A read shows the limit is not both running and in the configuration file, so devices connected to this server’s VPN may reach its private network, the provider’s internal services and other accounts’ devices. The next panel start tries again.',
    'pnow.vpn_forward_unknown.action': 'Open VPN',
} as const;

export type VpnFilterLinesScreenKey = keyof typeof enVpnFilterLinesScreens;
