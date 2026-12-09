# The VPN (WireGuard)

[Türkçe](VPN.tr.md)

The administrator sets the VPN up on the server (UDP 51820, interface `wg0`, tunnel
`10.8.0.0/24`, the server at `10.8.0.1`); customers and resellers with the VPN right add
devices. Every device configuration is a full tunnel (`AllowedIPs = 0.0.0.0/0`, DNS
`1.1.1.1`). How to use it: the user guide's VPN chapter (`docs/guide/en/30-vpn.md`).

## What a VPN client reaches (forward filter, 8 December 2026) {#forward-filter}

**What was wrong.** Since the VPN's first release (v0.1.0-alpha.1) the VPN's nftables table
`inet celikpanel_vpn` held a masquerade rule only, and IPv4 forwarding is on. Nothing
filtered forwarded packets, so a device could reach, with the server's address as its
source, the provider's private network, cloud-metadata addresses and other accounts' VPN
devices.

**The rule.** A packet that arrives on the VPN interface is forwarded only to a public
address of another machine, out of the interface the masquerade rule uses. In the same
table, chain `forward` (filter hook, policy accept), four rules drop and count such a
packet:

1. to the VPN interface itself (one device to another);
2. any IPv6 packet (the tunnel is IPv4 only: the server's peers allow only their `/32`,
   so WireGuard already drops IPv6 from them; the rule holds that none is forwarded);
3. to an IPv4 address in the one list of ranges that are not a public address of another
   machine, `sitesandbox.NotPublicIPv4()` (`internal/sitesandbox/addresses.go`): loopback,
   private, shared (100.64/10), link-local with 169.254.169.254, the metadata addresses
   in `DeniedAddresses`, multicast and reserved. The proxy site's check reads the same
   list (`proxyTargetInternalPrefixes = sitesandbox.NotPublicPrefixes`), and a test holds
   the two alike;
4. out of any interface other than the masquerade rule's (this server's own networks
   beyond the tunnel: a second network card, container bridges).

Packets to the server itself (input) and packets that did not arrive on the VPN
interface are not touched. Devices get `1.1.1.1` as DNS and use nothing on the tunnel
address `10.8.0.1`; they reach the internet through the server, and the server's public
services as from outside.

**Where it lives.** The filter is one nft transaction, written as a second `PostUp` line
right after the masquerade line, which stays byte for byte as earlier releases write it.
`wg-quick` brings it up with the interface and `PostDown` removes it with the table, so
the VPN works the same with CelikPanel stopped or removed (D-022).

**A new setup** writes the configuration with both lines.

**A server that already runs the VPN** gets the filter from one step after the panel's
start, in its own job (`vpn_forward_filter`), when the server is quiet, under the
background mutation lease (the side doors' pattern):

- Configuration and running table exactly as an earlier release wrote them: the running
  table gets the chain (one transaction, the interface stays up, connected devices keep
  their connection), it is read back, then the configuration gets the line, so the filter
  is there after a restart too. With the interface down, only the configuration gets the
  line. A second run finds both and changes nothing.
- Configuration or table changed by the owner (anything else in the interface section, or
  in the table outside the filter): nothing is changed. Problems now names it for the
  administrator with the exact line to add; the line leaves by itself once a read sees the
  filter (the VPN page, or an hourly read while the line stands).
- A step that fails: the VPN keeps running as it was. The interface is never taken down,
  the masquerade rule is never touched, a chain the running table took stays (it only
  limits). Problems now says it; the next start tries again.

**Never done:** no interface restart, no rewrite of a configuration that is not exactly
CelikPanel's, no change to the masquerade line, no removal of a chain, no button.

**Going back to an earlier release.** The earlier release recognises the new form as its
own: its configuration check (header, marker, `PostDown`) and its table check (marker,
postrouting chain, tunnel network, masquerade) both hold, so it keeps managing the VPN;
its peer sync keeps the interface section as it is, so the filter line stays. It never
deletes a running table (only a stale one while the interface is down, as before). The
filter therefore stays after going back.
