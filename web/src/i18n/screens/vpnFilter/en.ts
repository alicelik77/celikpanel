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
    'vpn.reach': 'The VPN carries your devices’ traffic to the internet. Through it your devices cannot reach this server’s private network, the cloud provider’s metadata service or other accounts’ VPN devices. This server’s own websites and mail stay reachable.',
    // Recent activity: the step added the limit by itself (audit action
    // vpn.forward_filter.applied).
    'dashboard.audit.action.vpn.forward_filter.applied': 'added the limit to the VPN: its devices reach only the internet',
} as const;

export type VpnFilterScreenKey = keyof typeof enVpnFilterScreens;
