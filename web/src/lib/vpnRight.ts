// The VPN right of one subscription, read from its entitlements: it has one,
// it never had one, or somebody ended it (stopped, or its time ran out). The
// server decides again on every change; this only chooses what the page says
// and whether it asks before the right is given once more.
//
// Bir aboneliğin VPN hakkı: var, hiç verilmemiş ya da sona erdirilmiş.
export interface Entitlement {
    product_id: string;
    status: string;
    expires_at?: string;
}

export type VPNRight =
    | { state: 'active' | 'none' }
    | { state: 'ended'; ranOut: boolean; until?: string };

export function vpnRight(entitlements: Entitlement[], now: number): VPNRight {
    const right = entitlements.find((item) => item.product_id === 'vpn');
    if (!right) return { state: 'none' };
    const until = right.expires_at || undefined;
    const ranOut = right.status === 'expired' || (right.status === 'active' && !!until && !(Date.parse(until) > now));
    if (right.status === 'active' && !ranOut) return { state: 'active' };
    return { state: 'ended', ranOut, until };
}
