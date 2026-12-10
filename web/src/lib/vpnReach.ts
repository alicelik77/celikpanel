// The VPN page's sentence about what a device reaches (the VPN's filter,
// 8 December 2026; fix round 10 December 2026): shown only while the panel's
// status says the filter is in place now (running and in the configuration,
// forward_filter "on"). In every other state - not in place, an earlier
// panel that does not say, no VPN - the page says nothing about reach to a
// customer; the administrator has the Problems now line.
//
// VPN sayfasının cihazın neye ulaştığı cümlesi yalnız süzgeç şu anda yerindeyken gösterilir.

export function vpnReachShown(status: { configured?: boolean; forward_filter?: string } | null | undefined): boolean {
    return Boolean(status?.configured) && status?.forward_filter === 'on';
}
