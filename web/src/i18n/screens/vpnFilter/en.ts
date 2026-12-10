// SCREEN catalogue part "vpnFilter" (8 December 2026; first fix round 10
// December 2026): the VPN's filter - what a VPN device reaches, said on the
// VPN page (vpn.reach) only while the filter is in place (running and in the
// configuration; the page's status says so), and the Recent activity
// sentence of the step. The Problems now lines are in the part
// "vpnFilterLines". One part of the screen copy; ../../index.tsx fetches
// every part in parallel and no screen renders before all of them have
// arrived.
//
// "vpnFilter" ekran parçası: süzgeç yerindeyken VPN cihazının neye ulaştığı ve
// adımın Son etkinlik cümlesi.

export const enVpnFilterScreens = {
    'vpn.reach': 'The VPN carries your devices’ traffic to the internet. This server’s private network, the provider’s internal services and other accounts’ VPN devices cannot be reached through it. What this server itself offers to the internet stays reachable, as from anywhere.',
    // Recent activity: the step added the limit by itself (audit action
    // vpn.forward_filter.applied).
    'dashboard.audit.action.vpn.forward_filter.applied': 'added the limit to the VPN: its devices reach only the internet',
} as const;

export type VpnFilterScreenKey = keyof typeof enVpnFilterScreens;
