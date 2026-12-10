# The VPN (WireGuard)

[Türkçe](VPN.tr.md)

The administrator sets the VPN up on the server (UDP 51820, interface `wg0`, tunnel
`10.8.0.0/24`, the server at `10.8.0.1`); customers and resellers with the VPN right add
devices. Every device configuration is a full tunnel (`AllowedIPs = 0.0.0.0/0`, DNS
`1.1.1.1`). How to use it: the user guide's VPN chapter (`docs/guide/en/30-vpn.md`).

## What a VPN client reaches (the VPN's filter, 8 December 2026; first fix round 10 December 2026) {#forward-filter}

**What was wrong.** Since the VPN's first release (v0.1.0-alpha.1) the VPN's nftables table
`inet celikpanel_vpn` held a masquerade rule only. The VPN setup turns IPv4 forwarding on for
the whole server (`net.ipv4.ip_forward=1`), not only for the tunnel. Nothing filtered the
VPN's traffic, so a device could reach, with the server's address as its source, the
provider's private network, cloud-metadata addresses and other accounts' VPN devices; and a
program on the server (any account's site) could open a connection to any device.

**The rule.** In the same table, besides the masquerade chain `postrouting`, three chains
(filter hook, priority 0, policy accept) drop and count. Every rule names `wg0` on the way
in or out, so traffic that neither enters nor leaves the VPN is never matched; forwarding
between the server's other interfaces stays as the server's own firewall decides.

1. **`forward`**, packets the server routes:
   - a device's packet to `wg0` (one device to another);
   - any IPv6 packet from a device (the tunnel is IPv4 only; WireGuard already drops IPv6
     from peers that allow only their `/32`);
   - a device's packet to an address that is not a public address of another machine: the
     one rule's IPv4 prefixes, `netguard.InternalIPv4Prefixes()` (`internal/netguard`; the
     proxy site's check and accounts' remote backup destinations judge by the same rule, and
     a test holds the set equal to `netguard.IsInternal`): loopback, private, shared,
     link-local with 169.254.169.254, one provider's platform address `168.63.129.16`,
     documentation, multicast and reserved ranges;
   - a device's packet out of any interface other than the masquerade one;
   - a device's TCP to port 25: mail leaves a device through its own provider's submission
     ports, never directly from this server's address;
   - a new flow towards `wg0` from any other interface (only replies reach a device).
2. **`output`**, packets the server itself sends: a new flow towards `wg0` opened by any
   account other than root. A hosted site's or program's code cannot open a connection to a
   VPN device. Root is excepted, so the server's owner can still test a device from the
   server. A packet without a socket (the kernel's own resets and ICMP errors) is not matched:
   the rule's account match does not match a packet without a socket, and such packets
   answer a device's own traffic, so they are replies (established or related) anyway.
3. **`input`**, packets to the server itself: from `wg0`, any IPv6 packet, and IPv4 to an
   address of that same not-public set other than the tunnel's own server address
   `10.8.0.1`. A device cannot reach a service that listens only on the server's
   private-network address.

What the server offers on its public addresses and on `10.8.0.1` stays as its firewall
decides, the same as from anywhere else.

**The masquerade interface** is the default route's interface at setup, written by name
into both the masquerade line and the filter line. If the default route later moves to
another interface (a renamed network card, a bridge, a second uplink), the devices' traffic
is dropped until the VPN is set up again: the filter fails closed, never open.

**Not covered.** Whatever the server offers on its public addresses and on its tunnel
address, as its firewall decides; and a provider's services on public addresses other than
the one named in the rule.

**Where it lives.** The filter is one `PostUp` line right after the masquerade line, which
stays byte for byte as earlier releases write it. The line is one nft transaction: it adds
the table if needed, and for each chain adds it, flushes it and fills it, so it is safe at
every start, also in a configuration without CelikPanel's `PostDown`. Every rule carries the
marker comment `celikpanel-vpn-filter-v1`: the filter's version. `PostDown` deletes the whole
table, so the VPN works the same with CelikPanel stopped or removed (D-022).

**A new setup** writes the configuration with both lines.

**A server that already runs the VPN** gets the filter from one step after the panel's
start. A read-only status comes first: where CelikPanel set up no VPN, or the WireGuard
configuration carries no marker of CelikPanel at all, nothing runs and nothing is shown.
Otherwise the step runs in its own job (`vpn_forward_filter`) when the server is quiet,
under the background mutation lease (the side doors' pattern), up to twelve attempts five
minutes apart:

- Configuration and running table as CelikPanel wrote them (without the filter, or with an
  earlier version's line): the running table gets the chains in one transaction that has no
  "add table" (if the VPN is restarting and the table is gone, the transaction fails whole
  and the step tries again); the interface stays up, connected devices keep their
  connection. The table is read back, then the configuration gets the line (the write
  re-reads the file and refuses if it changed meanwhile), then the table is read once more.
  With the interface down, only the configuration gets the line. A second run changes
  nothing.
- The Agent keeps a small record in its private state of having written the line. If the
  record says so and the configuration is back in the form without it, the server's owner
  removed it: nothing is written, and Problems now says so and what devices can reach again.
- Configuration, table or the configuration's permissions changed by the owner: nothing is
  changed; Problems now names it with the exact line to add.
- A step that fails: the VPN keeps running as it was. The interface is never taken down, the
  masquerade rule is never touched, chains the running table took stay (they only limit).

**Problems now** (administrator only) keeps two facts apart: the running VPN holds the
chains, and the configuration holds the line. A line leaves only when a read (the VPN page,
or the hourly read) sees both. While a line stands, or while the kept answer says the filter
is in place, the VPN's state is read every hour, read only: when the running rules are gone
while the configuration holds the line (a firewall service restart that cleared every
table), a line says that restarting the VPN loads them again. When every attempt after a
start found the server busy and a read says the VPN runs without the filter, a line says it
could not be checked yet, with the line to add now.

**The customer's VPN page** says what a device reaches only while the filter is in place
(running and in the configuration); otherwise it says nothing about reach.

**Never done:** no interface restart, no rewrite of a configuration that is not CelikPanel's,
no change to the masquerade line, no removal of a chain, no line put back that the owner
removed, no button.

**Going back to an earlier release.** The earlier release recognises the new form as its
own: its configuration check (header, marker, `PostDown`) and its table check (marker,
postrouting chain, tunnel network, masquerade) both hold, so it keeps managing the VPN; its
peer sync keeps the interface section as it is, so the filter line stays. It never deletes a
running table (only a stale one while the interface is down, as before). The three chains
therefore stay after going back, and the Agent's record stays unread in its private state.
